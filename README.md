# Personal API

A simple REST API built with Node.js and Express for HNG Stage 1 DevOps track.

## Live Deployment

- **URL**: http://13.51.174.110

## Local Setup

```bash
# Clone the repository
git clone https://github.com/seung-waedet/hng-devops-stage-1.git
cd hng-devops-stage-1

# Install dependencies
npm install

# Run locally
npm start
```

The server will start on port 3000 (or PORT environment variable).

## Endpoints

### GET /
Returns a simple status message.

**Response:**
```json
{
  "message": "API is running"
}
```

### GET /health
Health check endpoint.

**Response:**
```json
{
  "message": "healthy"
}
```

### GET /me
Returns developer information.

**Response:**
```json
{
  "name": "Seung-wa Akpan",
  "email": "victorakpan169@gmail.com",
  "github": "https://github.com/seung-waedet"
}
```

## Testing

```bash
# Test local endpoints
curl http://localhost:3000/
curl http://localhost:3000/health
curl http://localhost:3000/me
```

## Tech Stack

- Node.js
- Express.js
- Nginx (reverse proxy)
- Systemd (process manager)