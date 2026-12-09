package discovery

import (
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"sort"
	"strings"
	"time"
)

type Scanner struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

const (
	typeA   = 1
	typePTR = 12
	typeTXT = 16
	typeSRV = 33
)

var services = []string{"_uscan._tcp.local.", "_uscans._tcp.local."}

func Find(timeout time.Duration) ([]Scanner, error) {
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero, Port: 0})
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	group := &net.UDPAddr{IP: net.IPv4(224, 0, 0, 251), Port: 5353}
	q := buildQuery(services)
	if _, err := conn.WriteToUDP(q, group); err != nil {
		return nil, fmt.Errorf("send mDNS query (on macOS check Local Network permission): %w", err)
	}
	go func() {
		time.Sleep(300 * time.Millisecond)
		conn.WriteToUDP(q, group)
	}()

	st := newState()
	deadline := time.Now().Add(timeout)
	buf := make([]byte, 9000)
	for {
		conn.SetReadDeadline(deadline)
		n, from, err := conn.ReadFromUDP(buf)
		if err != nil {
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() {
				break
			}
			return nil, err
		}
		st.ingest(buf[:n], from.IP)
	}
	return st.result(), nil
}

func buildQuery(names []string) []byte {
	b := make([]byte, 12)
	binary.BigEndian.PutUint16(b[4:], uint16(len(names)))
	for _, n := range names {
		b = appendName(b, n)
		b = binary.BigEndian.AppendUint16(b, typePTR)
		b = binary.BigEndian.AppendUint16(b, 1)
	}
	return b
}

func appendName(b []byte, name string) []byte {
	for _, label := range strings.Split(strings.TrimSuffix(name, "."), ".") {
		b = append(b, byte(len(label)))
		b = append(b, label...)
	}
	return append(b, 0)
}

type srvRec struct {
	target string
	port   uint16
}

type state struct {
	instances map[string]string
	srv       map[string]srvRec
	txt       map[string]map[string]string
	addr      map[string]net.IP
	from      map[string]net.IP
}

func newState() *state {
	return &state{
		instances: map[string]string{}, srv: map[string]srvRec{},
		txt: map[string]map[string]string{}, addr: map[string]net.IP{},
		from: map[string]net.IP{},
	}
}

func (s *state) ingest(msg []byte, src net.IP) {
	if len(msg) < 12 {
		return
	}
	qd := int(binary.BigEndian.Uint16(msg[4:]))
	rr := int(binary.BigEndian.Uint16(msg[6:])) + int(binary.BigEndian.Uint16(msg[8:])) + int(binary.BigEndian.Uint16(msg[10:]))
	off := 12
	for i := 0; i < qd; i++ {
		_, n, err := readName(msg, off)
		if err != nil {
			return
		}
		off = n + 4
	}
	var seen []string
	for i := 0; i < rr; i++ {
		name, n, err := readName(msg, off)
		if err != nil || n+10 > len(msg) {
			return
		}
		typ := binary.BigEndian.Uint16(msg[n:])
		rdlen := int(binary.BigEndian.Uint16(msg[n+8:]))
		rd := n + 10
		if rd+rdlen > len(msg) {
			return
		}
		lname := strings.ToLower(name)
		switch typ {
		case typePTR:
			if isService(lname) {
				inst, _, err := readName(msg, rd)
				if err == nil {
					s.instances[strings.ToLower(inst)] = lname
					seen = append(seen, strings.ToLower(inst))
				}
			}
		case typeSRV:
			if rdlen >= 7 {
				target, _, err := readName(msg, rd+6)
				if err == nil {
					s.srv[lname] = srvRec{target: strings.ToLower(target), port: binary.BigEndian.Uint16(msg[rd+4:])}
					seen = append(seen, lname)
				}
			}
		case typeTXT:
			s.txt[lname] = parseTXT(msg[rd : rd+rdlen])
		case typeA:
			if rdlen == 4 {
				s.addr[lname] = net.IPv4(msg[rd], msg[rd+1], msg[rd+2], msg[rd+3])
			}
		}
		off = rd + rdlen
	}
	for _, inst := range seen {
		s.from[inst] = src
	}
}

func isService(name string) bool {
	for _, s := range services {
		if name == s {
			return true
		}
	}
	return false
}

func parseTXT(b []byte) map[string]string {
	m := map[string]string{}
	for i := 0; i < len(b); {
		l := int(b[i])
		i++
		if i+l > len(b) {
			break
		}
		kv := string(b[i : i+l])
		i += l
		if k, v, ok := strings.Cut(kv, "="); ok {
			m[strings.ToLower(k)] = v
		}
	}
	return m
}

func readName(msg []byte, off int) (string, int, error) {
	var labels []string
	end := -1
	for jumps := 0; jumps < 32; {
		if off >= len(msg) {
			return "", 0, errors.New("short name")
		}
		l := int(msg[off])
		switch {
		case l == 0:
			if end < 0 {
				end = off + 1
			}
			return strings.Join(labels, ".") + ".", end, nil
		case l&0xC0 == 0xC0:
			if off+1 >= len(msg) {
				return "", 0, errors.New("short pointer")
			}
			if end < 0 {
				end = off + 2
			}
			off = int(binary.BigEndian.Uint16(msg[off:]) & 0x3FFF)
			jumps++
		default:
			if off+1+l > len(msg) {
				return "", 0, errors.New("short label")
			}
			labels = append(labels, string(msg[off+1:off+1+l]))
			off += 1 + l
		}
	}
	return "", 0, errors.New("too many compression pointers")
}

func (s *state) result() []Scanner {
	byURL := map[string]Scanner{}
	for inst, svc := range s.instances {
		srv, ok := s.srv[inst]
		ip := s.from[inst]
		if ok {
			if a, ok := s.addr[srv.target]; ok {
				ip = a
			}
		}
		if ip == nil {
			continue
		}
		scheme, port := "http", uint16(80)
		if strings.HasPrefix(svc, "_uscans") {
			scheme, port = "https", 443
		}
		if ok && srv.port != 0 {
			port = srv.port
		}
		txt := s.txt[inst]
		rs := strings.Trim(txt["rs"], "/")
		if rs == "" {
			rs = "eSCL"
		}
		name := txt["ty"]
		if name == "" {
			name = strings.SplitN(inst, "._", 2)[0]
		}
		u := fmt.Sprintf("%s://%s:%d/%s", scheme, ip, port, rs)
		if prev, dup := byURL[ip.String()]; dup && strings.HasPrefix(prev.URL, "http://") {
			continue
		}
		byURL[ip.String()] = Scanner{Name: name, URL: u}
	}
	out := make([]Scanner, 0, len(byURL))
	for _, v := range byURL {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
