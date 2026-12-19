package streamclose

import "io"

type sink struct{ w io.Writer }

func Open(w io.Writer) io.WriteCloser {
	return &sink{w: w}
}

func (s *sink) Write(p []byte) (int, error) {
	for i := range p {
		chunk := p[i : i+1]
		_, err := s.w.Write([]byte{chunk[0]})
		if err != nil {
			return i, err
		}
	}
	return len(p), nil
}

func (s *sink) Close() error {
	_, err := s.w.Write([]byte("close\n"))
	return err
}
