// Copyright 2026
// license that can be found in the LICENSE file.

//go:build linux

package host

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
	nlmsgHeaderLen = syscall.NLMSG_HDRLEN
	rtaHeaderLen   = syscall.SizeofRtAttr

	// Linux RTA/IFLA constants not always exposed in older syscall tables.
	iflaOperState   = 16
	iflaPropList    = 52
	iflaAltIfname   = 53
	ifOperUnknown   = 0
	ifOperDown      = 2
	ifOperLowerDown = 7
	ifOperUp        = 6

	rtaTable    = 15
	rtTableMain = 254
)

var nlSeq atomic.Uint32

type netlinkSocket struct {
	fd  int
	pid uint32
}

func openNetlinkRouteSocket() (*netlinkSocket, error) {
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

	return &netlinkSocket{
		fd:  fd,
		pid: pid,
	}, nil
}

func (s *netlinkSocket) close() error {
	if s == nil || s.fd < 0 {
		return nil
	}

	err := syscall.Close(s.fd)
	s.fd = -1
	return err
}

func (s *netlinkSocket) dump(ctx context.Context, proto uint16, family uint8) ([]syscall.NetlinkMessage, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	seq := nlSeq.Add(1)

	// rtgenmsg payload (1 byte family) padded to NLMSG alignment.
	const payloadLen = 4
	totalLen := nlmsgHeaderLen + payloadLen

	buf := make([]byte, totalLen)
	nativeEndian.PutUint32(buf[0:4], uint32(totalLen))
	nativeEndian.PutUint16(buf[4:6], proto)
	nativeEndian.PutUint16(buf[6:8], syscall.NLM_F_REQUEST|syscall.NLM_F_DUMP)
	nativeEndian.PutUint32(buf[8:12], seq)
	nativeEndian.PutUint32(buf[12:16], s.pid)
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
					errno := int32(nativeEndian.Uint32(m.Data[:4]))
					if errno != 0 {
						return nil, fmt.Errorf("netlink error response proto %d: %w", proto, syscall.Errno(-errno))
					}
				}
				done = true
			default:
				// Copy m.Data so subsequent recvBuf overwrites do not corrupt slices.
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

type rtAttr struct {
	typ  uint16
	data []byte
}

func parseRtAttrs(b []byte) ([]rtAttr, error) {
	var attrs []rtAttr

	for len(b) >= rtaHeaderLen {
		rtaLen := int(nativeEndian.Uint16(b[0:2]))
		rtaType := nativeEndian.Uint16(b[2:4])

		if rtaLen < rtaHeaderLen || rtaLen > len(b) {
			return nil, fmt.Errorf("invalid rtattr length %d (remaining %d)", rtaLen, len(b))
		}

		attrs = append(attrs, rtAttr{
			typ:  rtaType,
			data: b[rtaHeaderLen:rtaLen],
		})

		aligned := rtaAlignOf(rtaLen)
		if aligned >= len(b) {
			break
		}
		b = b[aligned:]
	}

	return attrs, nil
}

func rtaAlignOf(attrlen int) int {
	return (attrlen + syscall.RTA_ALIGNTO - 1) & ^(syscall.RTA_ALIGNTO - 1)
}

func parseCString(b []byte) string {
	for i, c := range b {
		if c == 0 {
			return string(b[:i])
		}
	}
	return string(b)
}

var nativeEndian = detectNativeEndian()

func detectNativeEndian() binary.ByteOrder {
	var x uint16 = 0x0102
	if *(*byte)(unsafe.Pointer(&x)) == 0x02 {
		return binary.LittleEndian
	}
	return binary.BigEndian
}

func (s *netlinkSocket) getLinkByName(ctx context.Context, name string) (syscall.NetlinkMessage, error) {
	if err := ctx.Err(); err != nil {
		return syscall.NetlinkMessage{}, err
	}

	seq := nlSeq.Add(1)

	nameBytes := append([]byte(name), 0)
	attrLen := rtaHeaderLen + len(nameBytes)
	alignedAttrLen := rtaAlignOf(attrLen)
	totalLen := nlmsgHeaderLen + syscall.SizeofIfInfomsg + alignedAttrLen

	buf := make([]byte, totalLen)
	nativeEndian.PutUint32(buf[0:4], uint32(totalLen))
	nativeEndian.PutUint16(buf[4:6], syscall.RTM_GETLINK)
	nativeEndian.PutUint16(buf[6:8], syscall.NLM_F_REQUEST)
	nativeEndian.PutUint32(buf[8:12], seq)
	nativeEndian.PutUint32(buf[12:16], s.pid)

	attrOffset := nlmsgHeaderLen + syscall.SizeofIfInfomsg
	nativeEndian.PutUint16(buf[attrOffset:attrOffset+2], uint16(attrLen))
	nativeEndian.PutUint16(buf[attrOffset+2:attrOffset+4], syscall.IFLA_IFNAME)
	copy(buf[attrOffset+rtaHeaderLen:], nameBytes)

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
					errno := int32(nativeEndian.Uint32(m.Data[:4]))
					if errno != 0 {
						return syscall.NetlinkMessage{}, syscall.Errno(-errno)
					}
				}
				return syscall.NetlinkMessage{}, ErrNotFound
			case syscall.RTM_NEWLINK:
				dataCopy := make([]byte, len(m.Data))
				copy(dataCopy, m.Data)
				m.Data = dataCopy
				return m, nil
			}
		}
	}
}
