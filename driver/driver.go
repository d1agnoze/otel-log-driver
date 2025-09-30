package driver

import (
	"context"
	"fmt"
	"io"
	"sync"
	"syscall"
	"time"

	"github.com/containerd/fifo"
)

type contextInfo struct {
	Config              map[string]string `json:"Config"`
	ContainerID         string            `json:"ContainerID"`
	ContainerName       string            `json:"ContainerName"`
	ContainerEntrypoint string            `json:"ContainerEntrypoint"`
	ContainerArgs       []string          `json:"ContainerArgs"`
	ContainerImageID    string            `json:"ContainerImageID"`
	ContainerImageName  string            `json:"ContainerImageName"`
	ContainerCreated    time.Time         `json:"ContainerCreated"`
	ContainerEnv        []string          `json:"ContainerEnv"`
	ContainerLabels     map[string]string `json:"ContainerLabels"`
	LogPath             string            `json:"LogPath"`
	DaemonName          string            `json:"DaemonName"`
}

func newDriver() driver {
	return &openTelemetryDriver{
		reg: map[string]*logStream{},
		mu:  sync.Mutex{},
	}
}

type driver interface {
	startLogging(fifo string, info contextInfo) error
	stopLogging(fifo string) error
}

type logStream struct {
	// logger (handle parsed logs to OpenTelemetry)
	stream io.ReadCloser // fifo reader
	ctx    contextInfo
	config *loggerConfig
}

type openTelemetryDriver struct {
	reg map[string]*logStream // key: fifo path
	mu  sync.Mutex
}

func (d *openTelemetryDriver) startLogging(file string, info contextInfo) error {
	d.mu.Lock()
	if _, exists := d.reg[file]; exists {
		d.mu.Unlock()
		return fmt.Errorf("logger for %s already exists", file)
	}
	d.mu.Unlock()

	config, err := parseConfig(info.Config)
	if err != nil {
		return err
	}

	if err := config.validate(); err != nil {
		return err
	}

	f, err := fifo.OpenFifo(context.Background(), file, syscall.O_RDONLY, 0700)
	if err != nil {
		return fmt.Errorf("failed to open fifo %s: %w", file, err)
	}

	d.mu.Lock()

	stream := &logStream{
		stream: f,
		ctx:    info,
		config: config,
	}

	d.reg[file] = stream

	d.mu.Unlock()
	return nil
}

func (d *openTelemetryDriver) stopLogging(fifo string) error {
	d.mu.Lock()

	if log, ok := d.reg[fifo]; ok {
		log.stream.Close()
		delete(d.reg, fifo)
	}

	d.mu.Unlock()
	return nil
}
