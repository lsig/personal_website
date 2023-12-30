run: generate-css
	@templ generate
	@go run cmd/main.go

generate-css:
	@./tailwindcss -i assets/css/styles.css -o ./static/styles.css
