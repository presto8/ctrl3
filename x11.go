// x11.go — minimal pure-Go X11 client for the RECORD extension.
// No cgo, no libX11/libXtst: speaks the X11 wire protocol over the local socket.
package main

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	xKeyPress   = 2
	xKeyRelease = 3

	xRecordFromServer = 0
)

type xconn struct {
	conn       net.Conn
	r          *bufio.Reader
	seq        uint16
	minKeycode byte
	maxKeycode byte
	idBase     uint32
}

type xpacket struct {
	typ  byte
	seq  uint16
	body []byte // whole packet, including the 32-byte header
}

// dialDisplay connects to the X server named by $DISPLAY and performs the
// connection setup handshake.
func dialDisplay(display string) (*xconn, error) {
	if display == "" {
		return nil, errors.New("DISPLAY is not set")
	}
	host, dispNum, err := parseDisplay(display)
	if err != nil {
		return nil, err
	}

	var nc net.Conn
	if host == "" || host == "unix" {
		nc, err = net.Dial("unix", "/tmp/.X11-unix/X"+dispNum)
		if err != nil {
			return nil, fmt.Errorf("cannot connect to X display %s: %w", display, err)
		}
	} else {
		n, err := strconv.Atoi(dispNum)
		if err != nil {
			return nil, fmt.Errorf("bad display number in %q", display)
		}
		nc, err = net.Dial("tcp", net.JoinHostPort(host, strconv.Itoa(6000+n)))
		if err != nil {
			return nil, fmt.Errorf("cannot connect to X display %s: %w", display, err)
		}
	}

	c := &xconn{conn: nc, r: bufio.NewReader(nc)}
	if err := c.handshake(dispNum); err != nil {
		nc.Close()
		return nil, err
	}
	return c, nil
}

func parseDisplay(display string) (host, dispNum string, err error) {
	colon := strings.LastIndexByte(display, ':')
	if colon < 0 {
		return "", "", fmt.Errorf("bad DISPLAY %q", display)
	}
	hostPart := display[:colon]
	if i := strings.LastIndexByte(hostPart, '/'); i >= 0 {
		// e.g. "unix/:0" or "tcp/host:0"
		if proto := hostPart[:i]; proto == "unix" || proto == "local" {
			hostPart = "unix"
		} else {
			hostPart = hostPart[i+1:]
		}
	}
	rest := display[colon+1:]
	if dot := strings.IndexByte(rest, '.'); dot >= 0 {
		rest = rest[:dot]
	}
	if rest == "" {
		return "", "", fmt.Errorf("bad DISPLAY %q", display)
	}
	for _, ch := range rest {
		if ch < '0' || ch > '9' {
			return "", "", fmt.Errorf("bad DISPLAY %q", display)
		}
	}
	return hostPart, rest, nil
}

func (c *xconn) handshake(dispNum string) error {
	name, data := findAuth(dispNum)

	req := make([]byte, 12+pad4(len(name))+pad4(len(data)))
	req[0] = 'B' // big-endian: all fields are encoded big-endian
	req[1] = 0
	binary.BigEndian.PutUint16(req[2:4], 11)
	binary.BigEndian.PutUint16(req[4:6], 0)
	binary.BigEndian.PutUint16(req[6:8], uint16(len(name)))
	binary.BigEndian.PutUint16(req[8:10], uint16(len(data)))
	copy(req[12:], name)
	copy(req[12+pad4(len(name)):], data)
	if _, err := c.conn.Write(req); err != nil {
		return err
	}

	hdr := make([]byte, 8)
	if _, err := io.ReadFull(c.r, hdr); err != nil {
		return fmt.Errorf("reading X setup reply: %w", err)
	}
	if hdr[0] == 0 {
		reasonLen := int(hdr[1])
		reason := make([]byte, reasonLen)
		if _, err := io.ReadFull(c.r, reason); err != nil {
			return fmt.Errorf("X connection refused: %w", err)
		}
		return fmt.Errorf("X connection refused: %s", strings.TrimRight(string(reason), "\x00"))
	}
	if hdr[0] != 1 {
		return fmt.Errorf("unexpected X setup status %d", hdr[0])
	}
	extraLen := int(binary.BigEndian.Uint16(hdr[6:8])) * 4
	info := make([]byte, extraLen)
	if _, err := io.ReadFull(c.r, info); err != nil {
		return fmt.Errorf("reading X setup info: %w", err)
	}
	if len(info) < 28 {
		return errors.New("short X setup reply")
	}
	c.idBase = binary.BigEndian.Uint32(info[4:8])
	c.minKeycode = info[26]
	c.maxKeycode = info[27]
	return nil
}

// findAuth returns the MIT-MAGIC-COOKIE-1 name and data for the display from
// $XAUTHORITY or ~/.Xauthority. If none matches, it returns empty values,
// which works when the server allows unauthenticated local connections.
func findAuth(dispNum string) (name, data []byte) {
	const cookieName = "MIT-MAGIC-COOKIE-1"

	path := os.Getenv("XAUTHORITY")
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, nil
		}
		path = filepath.Join(home, ".Xauthority")
	}
	buf, err := os.ReadFile(path)
	if err != nil {
		return nil, nil
	}
	hostname, _ := os.Hostname()

	var wildcardName, wildcardData []byte
	pos := 0
	readField := func() ([]byte, bool) {
		if pos+2 > len(buf) {
			return nil, false
		}
		n := int(binary.BigEndian.Uint16(buf[pos : pos+2]))
		pos += 2
		if pos+n > len(buf) {
			return nil, false
		}
		v := buf[pos : pos+n]
		pos += n
		return v, true
	}
	for pos+2 <= len(buf) {
		family := binary.BigEndian.Uint16(buf[pos : pos+2])
		pos += 2
		addr, ok1 := readField()
		num, ok2 := readField()
		nm, ok3 := readField()
		dt, ok4 := readField()
		if !ok1 || !ok2 || !ok3 || !ok4 {
			break
		}
		if string(nm) != cookieName {
			continue
		}
		if len(num) != 0 && string(num) != dispNum {
			continue
		}
		switch family {
		case 256: // FamilyLocal
			if string(addr) == hostname {
				return nm, dt
			}
		case 0xffff: // FamilyWild
			if wildcardName == nil {
				wildcardName, wildcardData = nm, dt
			}
		}
	}
	return wildcardName, wildcardData
}

func pad4(n int) int { return (n + 3) &^ 3 }

// request sends a request whose first 4 bytes are (major, minor, length) and
// whose remaining bytes are body (padded to a multiple of 4).
func (c *xconn) request(major, minor byte, body []byte) uint16 {
	total := 4 + len(body)
	totalPad := pad4(total)
	buf := make([]byte, totalPad)
	buf[0] = major
	buf[1] = minor
	binary.BigEndian.PutUint16(buf[2:4], uint16(totalPad/4))
	copy(buf[4:], body)
	c.seq++
	if _, err := c.conn.Write(buf); err != nil {
		// The error surfaces on the next read as well; keep the sequence
		// consistent regardless.
		_ = err
	}
	return c.seq
}

func (c *xconn) readPacket() (xpacket, error) {
	hdr := make([]byte, 32)
	if _, err := io.ReadFull(c.r, hdr); err != nil {
		return xpacket{}, err
	}
	typ := hdr[0] & 0x7f // clear the send-event bit
	seq := binary.BigEndian.Uint16(hdr[2:4])
	extra := 0
	if typ == 1 { // reply
		extra = int(binary.BigEndian.Uint32(hdr[4:8])) * 4
	}
	body := make([]byte, 32+extra)
	copy(body, hdr)
	if extra > 0 {
		if _, err := io.ReadFull(c.r, body[32:]); err != nil {
			return xpacket{}, err
		}
	}
	return xpacket{typ: typ, seq: seq, body: body}, nil
}

func (c *xconn) waitReply(seq uint16) ([]byte, error) {
	for {
		p, err := c.readPacket()
		if err != nil {
			return nil, err
		}
		switch p.typ {
		case 0: // error
			code := p.body[1]
			bad := binary.BigEndian.Uint32(p.body[4:8])
			return nil, fmt.Errorf("X protocol error %d (bad value 0x%x, request seq %d)", code, bad, p.seq)
		case 1: // reply
			if p.seq == seq {
				return p.body, nil
			}
		default: // event: ignore
		}
	}
}

func (c *xconn) queryExtension(name string) (major, firstEvent, firstError byte, err error) {
	bodyLen := 4 + pad4(len(name))
	body := make([]byte, bodyLen)
	binary.BigEndian.PutUint16(body[0:2], uint16(len(name)))
	copy(body[4:], name)
	seq := c.request(98, 0, body)
	p, err := c.waitReply(seq)
	if err != nil {
		return 0, 0, 0, err
	}
	if len(p) < 32 || p[8] != 1 {
		return 0, 0, 0, fmt.Errorf("X extension %q is not available", name)
	}
	return p[9], p[10], p[11], nil
}

// ctrlKeycodes finds the keycodes currently mapped to Control_L / Control_R.
func (c *xconn) ctrlKeycodes() ([]byte, error) {
	count := int(c.maxKeycode-c.minKeycode) + 1
	if count <= 0 || count > 255 {
		return nil, fmt.Errorf("odd keycode range %d..%d", c.minKeycode, c.maxKeycode)
	}
	seq := c.request(101, 0, []byte{c.minKeycode, byte(count), 0, 0})
	p, err := c.waitReply(seq)
	if err != nil {
		return nil, err
	}
	if len(p) < 32 {
		return nil, errors.New("short GetKeyboardMapping reply")
	}
	per := int(p[1])
	total := int(binary.BigEndian.Uint32(p[4:8])) // number of keysyms (4 bytes each)
	if per == 0 || len(p) < 32+4*total {
		return nil, errors.New("malformed GetKeyboardMapping reply")
	}
	var codes []byte
	for i := 0; i < count; i++ {
		for j := 0; j < per; j++ {
			idx := i*per + j
			if idx >= total {
				break
			}
			ks := binary.BigEndian.Uint32(p[32+4*idx:])
			if ks == 0xffe3 || ks == 0xffe4 { // XK_Control_L, XK_Control_R
				codes = append(codes, c.minKeycode+byte(i))
				break
			}
		}
	}
	if len(codes) == 0 {
		return nil, errors.New("no keycode maps to Control_L or Control_R")
	}
	return codes, nil
}

// recordKeyEvents enables an X RECORD context for key press/release events and
// calls onEvent for each one until the connection ends or errors out.
func (c *xconn) recordKeyEvents(onEvent func(press bool, keycode byte)) error {
	recMajor, _, _, err := c.queryExtension("RECORD")
	if err != nil {
		return err
	}

	// CreateContext: one range (device events KeyPress..KeyRelease),
	// one client spec (AllClients), no datum flags (element header 0).
	ctxID := c.idBase
	body := make([]byte, 44)
	binary.BigEndian.PutUint32(body[0:4], ctxID)
	// body[4] = element header 0, body[5:8] padding
	binary.BigEndian.PutUint32(body[8:12], 1)  // num client specs
	binary.BigEndian.PutUint32(body[12:16], 1) // num ranges
	binary.BigEndian.PutUint32(body[16:20], 3) // XRecordAllClients
	// Range is 24 bytes at body[20:44].
	body[20+18] = xKeyPress
	body[20+19] = xKeyRelease
	c.request(recMajor, 1, body)

	// EnableContext: blocks and streams intercept replies on this sequence.
	enableSeq := c.request(recMajor, 5, []byte{byte(ctxID >> 24), byte(ctxID >> 16), byte(ctxID >> 8), byte(ctxID)})
	for {
		p, err := c.readPacket()
		if err != nil {
			return err
		}
		if p.typ == 0 {
			return fmt.Errorf("X RECORD error %d (request seq %d)", p.body[1], p.seq)
		}
		if p.typ != 1 || p.seq != enableSeq {
			continue // ignore anything else
		}
		if len(p.body) < 32 {
			continue
		}
		category := p.body[1]
		wordLen := int(binary.BigEndian.Uint32(p.body[4:8]))
		dataStart := 32
		dataEnd := dataStart + wordLen*4
		if dataEnd > len(p.body) {
			return errors.New("truncated X RECORD reply")
		}
		data := p.body[dataStart:dataEnd]
		if category != xRecordFromServer || len(data) < 32 {
			continue
		}
		// One reply can carry several 32-byte core events back to back.
		for off := 0; off+32 <= len(data); off += 32 {
			ev := data[off : off+32]
			switch ev[0] {
			case xKeyPress:
				onEvent(true, ev[1])
			case xKeyRelease:
				onEvent(false, ev[1])
			}
		}
	}
}
