# Usage: make up     -> builds and starts the API (:5461) and the frontend (:5173) in the background
#        make down   -> stops both
#        make logs   -> follows both logs
# PIDs and logs live in .run/.

RUN_DIR := .run

.PHONY: up down logs

up:
	@mkdir -p $(RUN_DIR)
	@if [ -f $(RUN_DIR)/backend.pid ] || [ -f $(RUN_DIR)/frontend.pid ]; then echo "Already running. Use make down first"; exit 1; fi
	$(MAKE) -C backend build web
	@[ -d frontend/node_modules ] || (cd frontend && pnpm install)
	@cd backend && setsid ./bin/web > ../$(RUN_DIR)/backend.log 2>&1 & echo $$! > $(RUN_DIR)/backend.pid
	@cd frontend && setsid ./node_modules/.bin/vite > ../$(RUN_DIR)/frontend.log 2>&1 & echo $$! > $(RUN_DIR)/frontend.pid
	@echo "Backend  -> http://localhost:5461 (log: $(RUN_DIR)/backend.log)"
	@echo "Frontend -> http://localhost:5173 (log: $(RUN_DIR)/frontend.log)"

down:
	@for app in backend frontend; do \
		pidfile=$(RUN_DIR)/$$app.pid; \
		if [ -f $$pidfile ]; then \
			kill -- -$$(cat $$pidfile) 2>/dev/null && echo "Stopped $$app" || echo "$$app was not running"; \
			rm -f $$pidfile; \
		fi; \
	done

logs:
	tail -f $(RUN_DIR)/backend.log $(RUN_DIR)/frontend.log
