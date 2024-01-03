run: generate-css
	@templ generate
	@go run cmd/main.go

generate-css:
	@./tailwindcss -i static/css/input.css -o ./static/css/styles.css --minify
