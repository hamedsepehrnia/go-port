# SkyPardaz Portfolio - Go Version

A static portfolio website built with pure Go without any frameworks or external libraries.

## Features

- ✨ Pure Go HTTP server
- 🎨 Beautiful responsive design
- 📱 Mobile-friendly interface
- 🌙 Dark mode toggle
- 📧 Contact form (basic implementation)
- 🚀 Fast and lightweight

## Getting Started

### Prerequisites

- Go 1.21 or higher

### Running the Server

1. Navigate to the project directory:
   ```bash
   cd "go portfolio"
   ```

2. Run the server:
   ```bash
   go run main.go
   ```

3. Open your browser and visit:
   ```
   http://localhost:8080
   ```

### Building for Production

To build a binary for production:

```bash
go build -o portfolio-server main.go
```

Then run:

```bash
./portfolio-server
```

## Project Structure

```
go portfolio/
├── main.go           # Go server code
├── go.mod           # Go module file
├── index.html       # Main HTML page
├── static/          # Static assets
│   ├── css/         # Stylesheets
│   ├── js/          # JavaScript files
│   └── img/         # Images
└── media/           # Uploaded media files
    ├── portfolio/   # Portfolio images
    └── team/        # Team member photos
```

## Customization

### Adding Content

- Edit `index.html` to update the content
- Add portfolio images to `/media/portfolio/`
- Add team photos to `/media/team/`
- Update styles in `/static/css/styles.css`

### Contact Form

The contact form currently logs submissions to the console. To make it functional:

1. Set up email sending (SMTP)
2. Add database storage
3. Implement proper validation

## Environment Variables

- `PORT`: Set the port number (default: 8080)

Example:
```bash
PORT=3000 go run main.go
```

## License

© 2026 All rights reserved by Sepehrnova.