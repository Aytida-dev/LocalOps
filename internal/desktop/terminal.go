package desktop

import (
	"errors"

	"localops/internal/core"
	"localops/internal/docker"
)

type Output struct {
	Data  []byte `json:"data"`
	Ended bool   `json:"ended"`
}

func (b *Bridge) OpenShell(lab string, cols, rows uint) (int, error) {
	active, err := b.Active()
	if err != nil {
		return 0, err
	}
	if active.ID != lab {
		return 0, core.ErrNotRunning
	}
	shell, err := b.current().Terminal(b.ctx, core.Task{ID: lab}, cols, rows)
	if err != nil {
		return 0, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.opened++
	b.shells[b.opened] = shell
	return b.opened, nil
}

func (b *Bridge) shell(id int) *docker.Shell {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.shells[id]
}

func (b *Bridge) ReadShell(id int) Output {
	shell := b.shell(id)
	if shell == nil {
		return Output{Ended: true}
	}
	buffer := make([]byte, 64<<10)
	n, err := shell.Read(buffer)
	return Output{Data: buffer[:n], Ended: err != nil}
}

func (b *Bridge) WriteShell(id int, text string) error {
	shell := b.shell(id)
	if shell == nil {
		return errors.New("the terminal is closed")
	}
	_, err := shell.Write([]byte(text))
	return err
}

func (b *Bridge) ResizeShell(id int, cols, rows uint) error {
	shell := b.shell(id)
	if shell == nil {
		return nil
	}
	return shell.Resize(b.ctx, cols, rows)
}

func (b *Bridge) CloseShell(id int) {
	b.mu.Lock()
	shell := b.shells[id]
	delete(b.shells, id)
	b.mu.Unlock()
	if shell != nil {
		shell.Close()
	}
}
