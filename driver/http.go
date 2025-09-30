package driver

import (
	"encoding/json"
	"errors"
	"github.com/docker/go-plugins-helpers/sdk"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

type HttpServer struct {
	srv *sdk.Handler
}

func (h *HttpServer) Start() error {
	slog.Info("starting server")

	go func() {
		if err := h.srv.ServeUnix("otel", 0); err != nil {
			if !errors.Is(err, http.ErrServerClosed) {
				panic(err)
			}
		}
	}()

	block()

	slog.Info("server shutdown")
	return nil
}

func NewHttpServer(addr string) *HttpServer {
	driver := newDriver()

	handler := sdk.NewHandler(`{"Implements": ["LogDriver"]}`)

	muxHandler(&handler, driver)

	return &HttpServer{
		srv: &handler,
	}
}

func muxHandler(m *sdk.Handler, d driver) {
	m.HandleFunc("/LogDriver.StartLogging", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			File string      `json:"File"`
			Info contextInfo `json:"Info"`
		}

		if err := requestParse(r, &body); err != nil {
			respondError(w, err)
			return
		}

		err := d.startLogging(body.File, body.Info)
		respondError(w, err)
	})

	m.HandleFunc("/LogDriver.StopLogging", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			File string `json:"File"`
		}

		if err := requestParse(r, &body); err != nil {
			respondError(w, err)
			return
		}

		err := d.stopLogging(body.File)
		respondError(w, err)
	})

	m.HandleFunc("/LogDriver.Capabilities", func(w http.ResponseWriter, r *http.Request) {
		capabilities := map[string]any{
			"ReadLogs": false,
		}

		if err := json.NewEncoder(w).Encode(capabilities); err != nil {
			return
		}
	})
}

func respondError(w http.ResponseWriter, err error) {
	errStr := ""
	if err != nil {
		errStr = err.Error()
	}

	response := map[string]any{
		"Err": errStr,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		return
	}
}

func requestParse(r *http.Request, v any) error {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return err
	}

	return nil
}

func block() {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	_ = <-c
}
