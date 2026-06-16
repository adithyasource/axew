package main

import (
	_ "embed"
	"fmt"
	"github.com/yaml/go-yaml"
	"go.jetify.com/sse"
	"log"
	"net/http"
	"os"
	"os/exec"
	"time"
)

type Command struct {
	Name   string `yaml:"name"`
	Cmd    string `yaml:"cmd"`
	Mode   string `yaml:"mode"`
	Output string `yaml:"-"`
}

type Config struct {
	TickInterval int       `yaml:"tick_interval"`
	Commands     []Command `yaml:"commands"`
}

//go:embed templates/index.html
var indexHTML []byte

func handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	w.Write(indexHTML)
}

func eventsHandler(config *Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := sse.Upgrade(r.Context(), w)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer conn.Close()

		// Local state for this connection
		buffers := make([]string, len(config.Commands))
		for i, c := range config.Commands {
			buffers[i] = c.Output
		}

		type update struct {
			index int
			out   string
		}
		updateChan := make(chan update)

		// Start a goroutine for each polling command
		for i, c := range config.Commands {
			if c.Mode == "static" {
				continue
			}

			go func(idx int, cmdCfg Command) {
				ticker := time.NewTicker(time.Duration(config.TickInterval) * time.Second)
				defer ticker.Stop()

				run := func() {
					// Use CommandContext so processes are killed if the client disconnects
					cmd := exec.CommandContext(r.Context(), "sh", "-c", cmdCfg.Cmd)
					out, _ := cmd.CombinedOutput()
					select {
					case updateChan <- update{idx, string(out)}:
					case <-r.Context().Done():
					}
				}

				run() // Initial fetch
				for {
					select {
					case <-ticker.C:
						run()
					case <-r.Context().Done():
						return
					}
				}
			}(i, c)
		}

		count := 0
		for {
			select {
			case up := <-updateChan:
				buffers[up.index] = up.out
				event := &sse.Event{
					ID: fmt.Sprintf("%d", count),
					Data: map[string]any{
						"count":   count,
						"time":    time.Now().Format(time.RFC3339),
						"buffers": buffers,
					},
				}

				if err := conn.SendEvent(r.Context(), event); err != nil {
					return
				}
				count++

			case <-r.Context().Done():
				return
			}
		}
	}
}

func main() {
	contents, err := os.ReadFile("./axew.yaml")
	if err != nil {
		fmt.Printf("axew.yaml doesnt exist")
		return
	}

	var config Config

	err = yaml.Unmarshal(contents, &config)

	if err != nil {
		fmt.Printf("axew.yaml couldnt be parsed")
		return
	}

	for i := range config.Commands {
		if config.Commands[i].Mode == "poll" {
			continue
		}

		cmd := exec.Command("sh", "-c", config.Commands[i].Cmd)
		stdout, err := cmd.Output()

		if err != nil {
			log.Printf("Static command %q failed: %v", config.Commands[i].Name, err)
			continue
		}

		config.Commands[i].Output = string(stdout)
	}

	http.HandleFunc("/", handler)
	http.HandleFunc("/events", eventsHandler(&config))
	http.ListenAndServe(":8080", nil)
}
