package docker

import (
	"context"
	"fmt"
	"time"

	"github.com/moby/moby/client"
)

type Shell struct {
	engine              *client.Client
	stream              client.HijackedResponse
	container, id, mark string
}

func OpenShell(ctx context.Context, container string, cols, rows uint) (*Shell, error) {
	endpoint, err := Endpoint(ctx)
	if err != nil {
		return nil, err
	}
	engine, err := client.New(client.WithHost(endpoint))
	if err != nil {
		return nil, err
	}
	s := &Shell{engine: engine, container: container, mark: fmt.Sprintf("/tmp/.tools/shell-%d", time.Now().UnixNano())}
	size := client.ConsoleSize{Height: rows, Width: cols}
	created, err := engine.ExecCreate(ctx, container, client.ExecCreateOptions{
		TTY: true, ConsoleSize: size, AttachStdin: true, AttachStdout: true, AttachStderr: true,
		Env: []string{"TERM=xterm-256color", "HISTFILE="},
		Cmd: []string{"sh", "-c", "echo $$ > " + s.mark + "\ncommand -v bash > /dev/null && exec bash --norc -i\nexec sh -i"},
	})
	if err != nil {
		engine.Close()
		return nil, err
	}
	s.id = created.ID
	attached, err := engine.ExecAttach(ctx, s.id, client.ExecAttachOptions{TTY: true, ConsoleSize: size})
	if err != nil {
		engine.Close()
		return nil, err
	}
	s.stream = attached.HijackedResponse
	return s, nil
}

func (s *Shell) Read(p []byte) (int, error) { return s.stream.Reader.Read(p) }

func (s *Shell) Write(p []byte) (int, error) { return s.stream.Conn.Write(p) }

func (s *Shell) Resize(ctx context.Context, cols, rows uint) error {
	_, err := s.engine.ExecResize(ctx, s.id, client.ExecResizeOptions{Height: rows, Width: cols})
	return err
}

func (s *Shell) Close() {
	s.stream.Close()
	s.engine.Close()
	Exec(context.Background(), 5, "", "exec", s.container, "sh", "-c", `kill -HUP "$(cat `+s.mark+`)"; rm -f `+s.mark)
}
