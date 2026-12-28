// Copyright 2026
// license that can be found in the LICENSE file.

//go:build linux

package netlink

import (
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"sync/atomic"
	"syscall"
	"unsafe"
)

const (
	HeaderLen    = syscall.NLMSG_HDRLEN
	RtaHeaderLen = syscall.SizeofRtAttr

	IflaOperState   = 16
	IflaPropList    = 52
	IflaAltIfname   = 53
	IfOperUnknown   = 0
	IfOperDown      = 2
	IfOperLowerDown = 7
	IfOperUp        = 6

	RtaTable    = 15
	RtTableMain = 254

	RtnhFDead     = 0x1
	RtnhFLinkdown = 0x10
	RtnhDeadMask  = RtnhFDead | RtnhFLinkdown
)

var (
	nlSeq        atomic.Uint32
	NativeEndian = detectNativeEndian()
)

func detectNativeEndian() binary.ByteOrder {
	var x uint16 = 0x0102
	if *(*byte)(unsafe.Pointer(&x)) == 0x02 {
		return binary.LittleEndian
	}
	return binary.BigEndian
}

// Socket wraps an AF_NETLINK NETLINK_ROUTE raw socket.
type Socket struct {
	fd  int
	pid uint32
}

// OpenRouteSocket opens and binds a NETLINK_ROUTE socket.
func OpenRouteSocket() (*Socket, error) {
	fd, err := syscall.Socket(syscall.AF_NETLINK, syscall.SOCK_RAW|syscall.SOCK_CLOEXEC, syscall.NETLINK_ROUTE)
	if err != nil {
		return nil, fmt.Errorf("open netlink route socket: %w", err)
	}

	sa := &syscall.SockaddrNetlink{
		Family: syscall.AF_NETLINK,
	}

	if err := syscall.Bind(fd, sa); err != nil {
		_ = syscall.Close(fd)
		return nil, fmt.Errorf("bind netlink route socket: %w", err)
	}

	bound, err := syscall.Getsockname(fd)
	if err != nil {
		_ = syscall.Close(fd)
		return nil, fmt.Errorf("getsockname netlink route socket: %w", err)
	}

	var pid uint32
	if nlAddr, ok := bound.(*syscall.SockaddrNetlink); ok {
		pid = nlAddr.Pid
	}

	return &Socket{
		fd:  fd,
		pid: pid,
	}, nil
}

// Close closes the underlying netlink socket.
func (s *Socket) Close() error {
	if s == nil || s.fd < 0 {
		return nil
	}

	err := syscall.Close(s.fd)
	s.fd = -1
	return err
}

// Dump sends a multipart NLM_F_DUMP request and collects all response messages until NLMSG_DONE.
func (s *Socket) Dump(ctx context.Context, proto uint16, family uint8) ([]syscall.NetlinkMessage, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	seq := nlSeq.Add(1)

	const payloadLen = 4
	totalLen := HeaderLen + payloadLen

	buf := make([]byte, totalLen)
	NativeEndian.PutUint32(buf[0:4], uint32(totalLen))
	NativeEndian.PutUint16(buf[4:6], proto)
	NativeEndian.PutUint16(buf[6:8], syscall.NLM_F_REQUEST|syscall.NLM_F_DUMP)
	NativeEndian.PutUint32(buf[8:12], seq)
	NativeEndian.PutUint32(buf[12:16], s.pid)
	buf[16] = family

	dest := &syscall.SockaddrNetlink{
		Family: syscall.AF_NETLINK,
	}

	if err := syscall.Sendto(s.fd, buf, 0, dest); err != nil {
		return nil, fmt.Errorf("netlink sendto proto %d: %w", proto, err)
	}

	recvBuf := make([]byte, os.Getpagesize()*8)
	var result []syscall.NetlinkMessage

	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		n, from, err := syscall.Recvfrom(s.fd, recvBuf, 0)
		if err != nil {
			if err == syscall.EINTR {
				continue
			}
			return nil, fmt.Errorf("netlink recvfrom proto %d: %w", proto, err)
		}

		if nlFrom, ok := from.(*syscall.SockaddrNetlink); ok && nlFrom.Pid != 0 {
			continue
		}

		msgs, err := syscall.ParseNetlinkMessage(recvBuf[:n])
		if err != nil {
			return nil, fmt.Errorf("parse netlink message proto %d: %w", proto, err)
		}

		done := false
		for _, m := range msgs {
			if m.Header.Seq != seq {
				continue
			}

			switch m.Header.Type {
			case syscall.NLMSG_DONE:
				done = true
			case syscall.NLMSG_ERROR:
				if len(m.Data) >= 4 {
					errno := int32(NativeEndian.Uint32(m.Data[:4]))
					if errno != 0 {
						return nil, fmt.Errorf("netlink error response proto %d: %w", proto, syscall.Errno(-errno))
					}
				}
				done = true
			default:
				dataCopy := make([]byte, len(m.Data))
				copy(dataCopy, m.Data)
				m.Data = dataCopy
				result = append(result, m)
			}
		}

		if done {
			break
		}
	}

	return result, nil
}

// Request sends a single netlink command with NLM_F_ACK and waits for kernel acknowledgment.
func (s *Socket) Request(ctx context.Context, proto uint16, flags uint16, payload []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	seq := nlSeq.Add(1)
	totalLen := HeaderLen + len(payload)

	buf := make([]byte, totalLen)
	NativeEndian.PutUint32(buf[0:4], uint32(totalLen))
	NativeEndian.PutUint16(buf[4:6], proto)
	NativeEndian.PutUint16(buf[6:8], flags|syscall.NLM_F_REQUEST|syscall.NLM_F_ACK)
	NativeEndian.PutUint32(buf[8:12], seq)
	NativeEndian.PutUint32(buf[12:16], s.pid)
	copy(buf[HeaderLen:], payload)

	dest := &syscall.SockaddrNetlink{
		Family: syscall.AF_NETLINK,
	}

	if err := syscall.Sendto(s.fd, buf, 0, dest); err != nil {
		return fmt.Errorf("netlink request sendto proto %d: %w", proto, err)
	}

	recvBuf := make([]byte, os.Getpagesize()*2)

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		n, from, err := syscall.Recvfrom(s.fd, recvBuf, 0)
		if err != nil {
			if err == syscall.EINTR {
				continue
			}
			return fmt.Errorf("netlink request recvfrom proto %d: %w", proto, err)
		}

		if nlFrom, ok := from.(*syscall.SockaddrNetlink); ok && nlFrom.Pid != 0 {
			continue
		}

		msgs, err := syscall.ParseNetlinkMessage(recvBuf[:n])
		if err != nil {
			return fmt.Errorf("parse netlink ack proto %d: %w", proto, err)
		}

		for _, m := range msgs {
			if m.Header.Seq != seq {
				continue
			}

			if m.Header.Type == syscall.NLMSG_ERROR {
				if len(m.Data) < 4 {
					return fmt.Errorf("short netlink ack message")
				}
				errno := int32(NativeEndian.Uint32(m.Data[:4]))
				if errno != 0 {
					return syscall.Errno(-errno)
				}
				return nil
			}
		}
	}
}

// GetLinkByName fetches a single RTM_NEWLINK message for the interface named name.
func (s *Socket) GetLinkByName(ctx context.Context, name string) (syscall.NetlinkMessage, error) {
	if err := ctx.Err(); err != nil {
		return syscall.NetlinkMessage{}, err
	}

	seq := nlSeq.Add(1)

	nameBytes := append([]byte(name), 0)
	attrLen := RtaHeaderLen + len(nameBytes)
	alignedAttrLen := RtaAlignOf(attrLen)
	totalLen := HeaderLen + syscall.SizeofIfInfomsg + alignedAttrLen

	buf := make([]byte, totalLen)
	NativeEndian.PutUint32(buf[0:4], uint32(totalLen))
	NativeEndian.PutUint16(buf[4:6], syscall.RTM_GETLINK)
	NativeEndian.PutUint16(buf[6:8], syscall.NLM_F_REQUEST)
	NativeEndian.PutUint32(buf[8:12], seq)
	NativeEndian.PutUint32(buf[12:16], s.pid)

	attrOffset := HeaderLen + syscall.SizeofIfInfomsg
	NativeEndian.PutUint16(buf[attrOffset:attrOffset+2], uint16(attrLen))
	NativeEndian.PutUint16(buf[attrOffset+2:attrOffset+4], syscall.IFLA_IFNAME)
	copy(buf[attrOffset+RtaHeaderLen:], nameBytes)

	dest := &syscall.SockaddrNetlink{
		Family: syscall.AF_NETLINK,
	}

	if err := syscall.Sendto(s.fd, buf, 0, dest); err != nil {
		return syscall.NetlinkMessage{}, fmt.Errorf("netlink sendto RTM_GETLINK(%s): %w", name, err)
	}

	recvBuf := make([]byte, os.Getpagesize()*2)

	for {
		if err := ctx.Err(); err != nil {
			return syscall.NetlinkMessage{}, err
		}

		n, from, err := syscall.Recvfrom(s.fd, recvBuf, 0)
		if err != nil {
			if err == syscall.EINTR {
				continue
			}
			return syscall.NetlinkMessage{}, fmt.Errorf("netlink recvfrom RTM_GETLINK(%s): %w", name, err)
		}

		if nlFrom, ok := from.(*syscall.SockaddrNetlink); ok && nlFrom.Pid != 0 {
			continue
		}

		msgs, err := syscall.ParseNetlinkMessage(recvBuf[:n])
		if err != nil {
			return syscall.NetlinkMessage{}, fmt.Errorf("parse netlink message RTM_GETLINK(%s): %w", name, err)
		}

		for _, m := range msgs {
			if m.Header.Seq != seq {
				continue
			}

			switch m.Header.Type {
			case syscall.NLMSG_ERROR:
				if len(m.Data) >= 4 {
					errno := int32(NativeEndian.Uint32(m.Data[:4]))
					if errno != 0 {
						return syscall.NetlinkMessage{}, syscall.Errno(-errno)
					}
				}
				return syscall.NetlinkMessage{}, syscall.ENODEV
			case syscall.RTM_NEWLINK:
				dataCopy := make([]byte, len(m.Data))
				copy(dataCopy, m.Data)
				m.Data = dataCopy
				return m, nil
			}
		}
	}
}

// RtAttr represents a decoded Netlink route attribute.
type RtAttr struct {
	Type uint16
	Data []byte
}

// ParseRtAttrs decodes a slice of Netlink rtattr structures.
func ParseRtAttrs(b []byte) ([]RtAttr, error) {
	var attrs []RtAttr

	for len(b) >= RtaHeaderLen {
		rtaLen := int(NativeEndian.Uint16(b[0:2]))
		rtaType := NativeEndian.Uint16(b[2:4])

		if rtaLen < RtaHeaderLen || rtaLen > len(b) {
			return nil, fmt.Errorf("invalid rtattr length %d (remaining %d)", rtaLen, len(b))
		}

		attrs = append(attrs, RtAttr{
			Type: rtaType,
			Data: b[RtaHeaderLen:rtaLen],
		})

		aligned := RtaAlignOf(rtaLen)
		if aligned >= len(b) {
			break
		}
		b = b[aligned:]
	}

	return attrs, nil
}

// AppendRtAttr appends a properly aligned rtattr TLV to buf.
func AppendRtAttr(buf []byte, attrType uint16, data []byte) []byte {
	attrLen := RtaHeaderLen + len(data)
	alignedLen := RtaAlignOf(attrLen)

	start := len(buf)
	buf = append(buf, make([]byte, alignedLen)...)
	NativeEndian.PutUint16(buf[start:start+2], uint16(attrLen))
	NativeEndian.PutUint16(buf[start+2:start+4], attrType)
	copy(buf[start+RtaHeaderLen:], data)

	return buf
}

// AppendRtAttrUint32 appends a uint32 rtattr TLV to buf.
func AppendRtAttrUint32(buf []byte, attrType uint16, val uint32) []byte {
	var raw [4]byte
	NativeEndian.PutUint32(raw[:], val)
	return AppendRtAttr(buf, attrType, raw[:])
}

// RtaAlignOf rounds attrlen up to RTA_ALIGNTO.
func RtaAlignOf(attrlen int) int {
	return (attrlen + syscall.RTA_ALIGNTO - 1) & ^(syscall.RTA_ALIGNTO - 1)
}

// ParseCString extracts a NUL-terminated string from b.
func ParseCString(b []byte) string {
	for i, c := range b {
		if c == 0 {
			return string(b[:i])
		}
	}
	return string(b)
}
