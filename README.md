# Go Polling Demo

A comprehensive demonstration of **Short Polling** vs **Long Polling** patterns implemented in Go, showcasing real-time communication strategies for web applications.

## 🎯 What This Demo Shows

This application simulates a server provisioning system where you can:
- Create virtual servers asynchronously
- Monitor their status using different polling strategies
- Understand the trade-offs between short and long polling approaches

## 🚀 Features

- **Short Polling**: Immediate status checks with regular intervals
- **Long Polling**: Efficient status monitoring with timeout handling
- **Async Job Processing**: Simulated server provisioning with status progression

## 🏗️ Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Client        │    │   Go API        │    │   MySQL DB      │
│   (Browser/     │◄──►│   (Gin Server)  │◄──►│   (Status       │
│   Terminal)     │    │   Port: 8080    │    │    Storage)     │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

## 📋 Prerequisites

- Docker and Docker Compose
- Go 1.21+ (optional, for local development)

## 🚀 Quick Start

1. **Clone the repository**
   ```bash
   git clone <your-repo-url>
   cd polling-demo
   ```

2. **Start the application**
   ```bash
   docker-compose up --build
   ```

3. **Test the API**
   ```bash
   # Create a server
   curl -X POST http://localhost:8080/servers/1
   
   # Check status (short polling)
   curl http://localhost:8080/short/status/1
   
   # Long polling (wait for status change)
   curl "http://localhost:8080/long/status/1?currentStatus=REQUESTED"
   ```

## 📚 API Endpoints

### Create Server
```bash
POST /servers/:server_id
```
Starts an async server creation process.

**Example:**
```bash
curl -X POST http://localhost:8080/servers/123
# Response: {"submitted":"ok"}
```

### Short Polling
```bash
GET /short/status/:server_id
```
Returns the current status immediately.

**Example:**
```bash
curl http://localhost:8080/short/status/123
# Response: {"status":"IN_PROGRESS"}
```

### Long Polling
```bash
GET /long/status/:server_id?currentStatus=STATUS
```
Waits for status to change from the specified current status (up to 30 seconds).

**Example:**
```bash
curl "http://localhost:8080/long/status/123?currentStatus=TODO"
# Response: {"changed":true,"status":"IN_PROGRESS"}
```
