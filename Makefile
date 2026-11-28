TAILWIND_VERSION := v3.4.17

UNAME_S := $(shell uname -s)
UNAME_M := $(shell uname -m)
TAILWIND_OS := $(if $(filter Darwin,$(UNAME_S)),macos,linux)
TAILWIND_ARCH := $(if $(filter arm64 aarch64,$(UNAME_M)),arm64,x64)

build: generate-css
	@templ generate
	@go run ./cmd/build

run: generate-css
	@templ generate
	@go run ./cmd/build -serve :3000

generate-css: tailwindcss
	@./tailwindcss -i static/css/input.css -o ./static/css/styles.css --minify

# Downloads the Tailwind standalone CLI for this machine on first use.
tailwindcss:
	curl -sSLo tailwindcss https://github.com/tailwindlabs/tailwindcss/releases/download/$(TAILWIND_VERSION)/tailwindcss-$(TAILWIND_OS)-$(TAILWIND_ARCH)
	chmod +x tailwindcss
