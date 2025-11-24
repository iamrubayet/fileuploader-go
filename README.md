# File Uploader - Go

A simple file upload service built with Go and Gin framework that saves uploaded files to local storage.

## Overview

This is a basic HTTP file uploader that accepts multiple files via POST request and saves them to a local `destination` folder. It demonstrates fundamental file handling in Go web applications.

## Features

- Multiple file upload support
- RESTful API endpoint
- Local filesystem storage
- Error handling for file operations

## Prerequisites

- Go 1.16 or higher
- Git

## Installation

1. Clone the repository:
```bash
git clone https://github.com/iamrubayet/fileuploader-go.git
cd fileuploader-go
```

2. Install dependencies:
```bash
go mod download
```

## Usage

1. Start the server:
```bash
go run main.go
```

The server will start on `http://localhost:8080`

2. Upload files using curl:
```bash
curl -X POST http://localhost:8080/upload \
  -F "files=@/path/to/your/file1.txt" \
  -F "files=@/path/to/your/file2.jpg"
```

3. Or use Postman:
   - Method: `POST`
   - URL: `http://localhost:8080/upload`
   - Body: `form-data`
   - Key: `files` (type: File)
   - Select multiple files

## Project Structure

```
.
├── main.go           # Main application with upload handler
├── destination/      # Uploaded files storage directory
├── go.mod           # Go module dependencies
└── README.md        # Project documentation
```

## API Endpoints

### POST /upload

Uploads one or more files to the server.

**Request:**
- Method: `POST`
- Content-Type: `multipart/form-data`
- Form field: `files` (can include multiple files)

**Response:**

Success (200):
```json
{
  "status": "files uploaded successfully"
}
```

Error (400/500):
```json
{
  "error": "error message"
}
```

## How It Works

1. Client sends a POST request with files in `multipart/form-data` format
2. Server receives the multipart form using Gin's `MultipartForm()` method
3. Each file is processed and saved to the `./destination` directory
4. Server responds with success or error status

## Code Flow

```
Client Request
    ↓
POST /upload (handleUpload)
    ↓
Extract multipart form
    ↓
Loop through files[]
    ↓
saveFile() for each file
    ↓
Open source file → Create destination file → Copy content
    ↓
Return JSON response
```

## Limitations

⚠️ **This is a basic implementation for learning purposes:**

- Files are stored on local filesystem (not production-ready)
- No file validation (size, type, name)
- No authentication/authorization
- Files lost if server restarts (no persistent storage)
- Doesn't scale across multiple servers
- No duplicate filename handling

## Production Considerations

For production environments, consider:

- **Cloud Storage**: Use AWS S3 or MinIO for persistent, scalable storage
- **File Validation**: Check file types, sizes, and sanitize filenames
- **Security**: Add authentication, rate limiting, and virus scanning
- **Metadata**: Store file information in a database
- **CDN**: Serve files through a CDN for better performance
- **Error Recovery**: Implement proper logging and error handling

## Dependencies

- [Gin Web Framework](https://github.com/gin-gonic/gin) - HTTP web framework

## License

MIT

## Author

[@iamrubayet](https://github.com/iamrubayet)
