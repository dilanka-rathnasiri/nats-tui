SESSION := nats-tui

.PHONY: dev stop build run

dev:
	@if ! tmux has-session -t $(SESSION) 2>/dev/null; then \
		tmux new-session -d -s $(SESSION) -c "$(CURDIR)"; \
		tmux set-option -w -t $(SESSION):0 remain-on-exit on; \
		tmux split-window -h -t $(SESSION):0 -l 35% -c "$(CURDIR)" "air"; \
		tmux select-pane -t $(SESSION):0.0; \
	fi
	@if [ -n "$$TMUX" ]; then \
		tmux switch-client -t $(SESSION); \
	else \
		tmux attach-session -t $(SESSION); \
	fi

stop:
	@tmux kill-session -t $(SESSION) 2>/dev/null || true

build:
	go build -o ./tmp/main ./cmd/nats-tui

run:
	go run ./cmd/nats-tui
