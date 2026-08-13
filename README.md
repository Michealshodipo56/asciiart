# ASCII Art Generator

A web-based ASCII art generator built with Go, HTML, and CSS.

## Features

- Convert text to ASCII art using different fonts
- Three font styles: Standard, Shadow, ThinkerToy
- Modern, responsive web interface
- Clean and user-friendly design

## How to Run

1. Make sure Go is installed on your system
2. Clone or navigate to this project directory
3. Run the application:

```bash
go run main.go core.go
```

Or build and run:

```bash
go build -o ascii-art .
./ascii-art
```

4. Open your web browser and go to: `http://localhost:8080`

## Usage

1. Enter your text in the input field
2. Select a font style (Standard, Shadow, or ThinkerToy)
3. Click "GENERATE ASCII ART" to create your ASCII art
4. The result will appear in the output panel

## Project Structure

- `main.go` - Web server and HTTP handlers
- `core.go` - ASCII art generation logic
- `template/` - HTML templates and CSS styles
- `banners/` - Font definition files
- `go.mod` - Go module definition

## Font Files

The application uses banner files located in the `banners/` directory:
- `standard.txt` - Standard ASCII font
- `shadow.txt` - Shadow effect font  
- `thinkertoy.txt` - ThinkerToy font style

Each banner file contains ASCII character definitions for printable ASCII characters (32-126).