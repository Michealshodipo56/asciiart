<div align="center">
  <a href="https://asciiarts.vercel.app/"><img src=".github/readme-banner.svg" alt="ASCII Art Generator project preview" width="900"></a>

# ASCII Art Generator

**Turn words into type you can see.**

[![Open live site](https://img.shields.io/badge/Open%20live%20site-96D58B?style=for-the-badge&logo=vercel&logoColor=121212)](https://asciiarts.vercel.app/)

</div>

Go-powered ASCII art web app with three text styles and browser-based output.

## At a glance

| Explore | What it does |
| --- | --- |
| **Enter text** | Start with a short phrase or test the character set. |
| **Pick a style** | Switch among Standard, Shadow and ThinkerToy. |
| **Generate** | Preview the rendered characters in the browser. |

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
