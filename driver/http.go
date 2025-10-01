package driver

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

const (
	httpRouteStartLogging   string = "/LogDriver.StartLogging"
	httpRouteStopLogging    string = "/LogDriver.StopLogging"
	httpRouteCapabilities   string = "/LogDriver.Capabilities"
	httpRoutePluginActivate string = "/Plugin.Activate"
)

type HttpServer struct {
	srv *http.Server
}

func (h *HttpServer) Start() error {
	slog.Info("starting server")

	go func() {
		if err := h.srv.ListenAndServe(); err != nil {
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

	return &HttpServer{
		srv: &http.Server{
			Handler: muxHandler(driver),
			Addr:    addr,
		},
	}
}

func muxHandler(d driver) *http.ServeMux {
	m := http.NewServeMux()

	m.HandleFunc(httpRoutePluginActivate, func(w http.ResponseWriter, r *http.Request) {
		implementation := map[string]any{
			"Implements": []string{"LogDriver"},
		}

		if err := json.NewEncoder(w).Encode(implementation); err != nil {
			return
		}
	})

	m.HandleFunc(httpRouteStartLogging, func(w http.ResponseWriter, r *http.Request) {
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

	m.HandleFunc(httpRouteStopLogging, func(w http.ResponseWriter, r *http.Request) {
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

	m.HandleFunc(httpRouteCapabilities, func(w http.ResponseWriter, r *http.Request) {
		capabilities := map[string]any{
			"ReadLogs": false,
		}

		if err := json.NewEncoder(w).Encode(capabilities); err != nil {
			return
		}
	})

	return m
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
