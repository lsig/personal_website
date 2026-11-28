build: generate-css
	@templ generate
	@go run ./cmd/build

run: generate-css
	@templ generate
	@go run ./cmd/build -serve :3000

generate-css:
	@npx tailwindcss -i static/css/input.css -o ./static/css/styles.css --minify
