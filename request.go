package retryablehttp

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
)

// Request wraps the metadata needed to write HTTP requests.
type Request struct {
	body io.ReadSeeker
	*http.Request
}

// NewRequest creates a new Request.
func NewRequest(method, url string, body interface{}) (*Request, error) {
	return NewRequestWithContext(context.Background(), method, url, body)
}

// NewRequestWithContext creates a new Request with a context.
func NewRequestWithContext(ctx context.Context, method, url string, body interface{}) (*Request, error) {
	var rc io.ReadSeeker
	if body != nil {
		switch b := body.(type) {
		case io.ReadSeeker:
			rc = b
		case io.Reader:
			buf := new(bytes.Buffer)
			if _, err := io.Copy(buf, b); err != nil {
				return nil, err
			}
			rc = bytes.NewReader(buf.Bytes())
		default:
			return nil, fmt.Errorf("unexpected body type %T", body)
		}
	}

	httpReq, err := http.NewRequestWithContext(ctx, method, url, rc)
	if err != nil {
		return nil, err
	}

	if rc != nil {
		httpReq.GetBody = func() (io.ReadCloser, error) {
			_, err := rc.Seek(0, 0)
			if err != nil {
				return nil, err
			}
			return io.NopCloser(rc), nil
		}
	}

	return &Request{body: rc, Request: httpReq}, nil
}

// FromRequest wraps a standard http.Request in a retryablehttp.Request.
func FromRequest(r *http.Request) (*Request, error) {
	if r == nil {
		return nil, nil
	}

	var body io.ReadSeeker
	if r.Body != nil && r.Body != http.NoBody {
		var err error
		body, err = makeReaderSeeker(r.Body)
		if err != nil {
			return nil, err
		}
		r.Body = io.NopCloser(body)
		r.GetBody = func() (io.ReadCloser, error) {
			_, err := body.Seek(0, 0)
			if err != nil {
				return nil, err
			}
			return io.NopCloser(body), nil
		}
	}

	return &Request{body: body, Request: r}, nil
}

func makeReaderSeeker(r io.ReadCloser) (io.ReadSeeker, error) {
	if r == http.NoBody {
		return nil, nil
	}
	switch b := r.(type) {
	case io.ReadSeeker:
		return b, nil
	}

	buf := new(bytes.Buffer)
	if _, err := io.Copy(buf, r); err != nil {
		return nil, err
	}
	return bytes.NewReader(buf.Bytes()), nil
}

// BodyBytes is a utility to easily grab the body of a Request. It has the
// side-effect of resetting the seek pointer of the body to the start.
func (r *Request) BodyBytes() ([]byte, error) {
	if r.body == nil {
		return nil, nil
	}
	if _, err := r.body.Seek(0, 0); err != nil {
		return nil, err
	}
	return io.ReadAll(r.body)
}
