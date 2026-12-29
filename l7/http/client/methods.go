// Copyright 2026
// license that can be found in the LICENSE file.

package client

import (
	"context"
	"net/http"
	"net/url"

	"github.com/name212/netpacket/l7/params/unix"
	l7url "github.com/name212/netpacket/l7/url"
)

// Get sends an HTTP GET request to path.
func (c *Client) Get(parent context.Context, path string, opts ...RequestOpt) (*ResponseBody, error) {
	return c.do(parent, http.MethodGet, path, opts)
}

// Get sends a one-off HTTP GET request to path on addr.
func Get(parent context.Context, addr Addr, path string, opts ...RequestOpt) (*ResponseBody, error) {
	c, err := NewClient(addr)
	if err != nil {
		return nil, err
	}

	return c.Get(parent, path, opts...)
}

// GetURL sends a one-off HTTP GET request to u.
func GetURL(parent context.Context, u *url.URL, opts ...RequestOpt) (*ResponseBody, error) {
	c, err := NewClientForURL(u)
	if err != nil {
		return nil, err
	}

	return c.Get(parent, fullPathFromURL(u), opts...)
}

// Post sends an HTTP POST request to path.
func (c *Client) Post(parent context.Context, path string, opts ...RequestOpt) (*ResponseBody, error) {
	return c.do(parent, http.MethodPost, path, opts)
}

// Post sends a one-off HTTP POST request to path on addr.
func Post(parent context.Context, addr Addr, path string, opts ...RequestOpt) (*ResponseBody, error) {
	c, err := NewClient(addr)
	if err != nil {
		return nil, err
	}

	return c.Post(parent, path, opts...)
}

// PostURL sends a one-off HTTP POST request to u.
func PostURL(parent context.Context, u *url.URL, opts ...RequestOpt) (*ResponseBody, error) {
	c, err := NewClientForURL(u)
	if err != nil {
		return nil, err
	}

	return c.Post(parent, l7url.GetFullPathFromURL(u), opts...)
}

// Head sends an HTTP HEAD request to path and closes the response.
func (c *Client) Head(parent context.Context, path string, opts ...RequestOpt) error {
	r, err := c.do(parent, http.MethodHead, path, opts)

	err = appendErr(err, r.Close())

	return err
}

// Head sends a one-off HTTP HEAD request to path on addr.
func Head(parent context.Context, addr Addr, path string, opts ...RequestOpt) error {
	c, err := NewClient(addr)
	if err != nil {
		return err
	}

	return c.Head(parent, path, opts...)
}

// HeadURL sends a one-off HTTP HEAD request to u.
func HeadURL(parent context.Context, u *url.URL, opts ...RequestOpt) error {
	c, err := NewClientForURL(u)
	if err != nil {
		return err
	}

	return c.Head(parent, fullPathFromURL(u), opts...)
}

// Delete sends an HTTP DELETE request to path.
func (c *Client) Delete(parent context.Context, path string, opts ...RequestOpt) (*ResponseBody, error) {
	return c.do(parent, http.MethodDelete, path, opts)
}

// Delete sends a one-off HTTP DELETE request to path on addr.
func Delete(parent context.Context, addr Addr, path string, opts ...RequestOpt) (*ResponseBody, error) {
	c, err := NewClient(addr)
	if err != nil {
		return nil, err
	}

	return c.Delete(parent, path, opts...)
}

// DeleteURL sends a one-off HTTP DELETE request to u.
func DeleteURL(parent context.Context, u *url.URL, opts ...RequestOpt) (*ResponseBody, error) {
	c, err := NewClientForURL(u)
	if err != nil {
		return nil, err
	}

	return c.Delete(parent, fullPathFromURL(u), opts...)
}

// Put sends an HTTP PUT request to path.
func (c *Client) Put(parent context.Context, path string, opts ...RequestOpt) (*ResponseBody, error) {
	return c.do(parent, http.MethodPut, path, opts)
}

// Put sends a one-off HTTP PUT request to path on addr.
func Put(parent context.Context, addr Addr, path string, opts ...RequestOpt) (*ResponseBody, error) {
	c, err := NewClient(addr)
	if err != nil {
		return nil, err
	}

	return c.Put(parent, path, opts...)
}

// PutURL sends a one-off HTTP PUT request to u.
func PutURL(parent context.Context, u *url.URL, opts ...RequestOpt) (*ResponseBody, error) {
	c, err := NewClientForURL(u)
	if err != nil {
		return nil, err
	}

	return c.Put(parent, fullPathFromURL(u), opts...)
}

// Patch sends an HTTP PATCH request to path.
func (c *Client) Patch(parent context.Context, path string, opts ...RequestOpt) (*ResponseBody, error) {
	return c.do(parent, http.MethodPatch, path, opts)
}

// Patch sends a one-off HTTP PATCH request to path on addr.
func Patch(parent context.Context, addr Addr, path string, opts ...RequestOpt) (*ResponseBody, error) {
	c, err := NewClient(addr)
	if err != nil {
		return nil, err
	}

	return c.Patch(parent, path, opts...)
}

// PatchURL sends a one-off HTTP PATCH request to u.
func PatchURL(parent context.Context, u *url.URL, opts ...RequestOpt) (*ResponseBody, error) {
	c, err := NewClientForURL(u)
	if err != nil {
		return nil, err
	}

	return c.Patch(parent, fullPathFromURL(u), opts...)
}


func fullPathFromURL(u *url.URL) string {
	if u != nil && u.Scheme == l7url.SchemeUnix {
		_, httpPath, err := unix.SplitUnixURL(u.String())
		if err == nil {
			return httpPath
		}

		return "/"
	}

	return l7url.GetFullPathFromURL(u)
}
