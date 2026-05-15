# Deployment Checklist - Tencent Cloud Lighthouse

## Financial Market Price Aggregator MVP

**Target Platform**: Tencent Cloud Lighthouse (Light House Server)

**Deployment Method**: Browser Console (No SSH) + Git Repository

**Architecture**: Docker Compose for All Services

---

## Pre-Deployment Checklist

Before deployment, ensure you have:

- [x] Backend code ready (`go build` successful)
- [x] Frontend code ready (`npm run build` successful)
- [x] `.env` file with production credentials
- [x] Supabase credentials configured
- [x] Redis & RabbitMQ accessible from cloud
- [x] Domain name (optional, for custom domain)
- [x] Tencent Cloud Lighthouse instance created
- [x] Git repository created (GitHub/GitLab)
- [x] Project pushed to Git repository

---

## Phase 1: Server Preparation (30-45 minutes)

### 1.1 Lighthouse Instance Setup

- [ ] Log in to [Tencent Cloud Console](https://console.cloud.tencent.com/lighthouse)
- [ ] Navigate to **Lighthouse** > **Instances**
- [ ] Select or create a Lighthouse instance (recommended: 2 CPU, 4GB RAM)
- [ ] Ensure instance has:
  - [ ] Public IP address
  - [ ] Security group allows ports: 80 (HTTP), 443 (HTTPS)
  - [ ] Ubuntu/CentOS OS (recommended: Ubuntu 20.04+)

**Time**: 10-15 minutes

---

### 1.2 Access Server via Browser Console

**Method**: Use Tencent Cloud Browser Console (no SSH needed)

1. In Lighthouse console, click **Console** on your instance
2. This opens a browser-based terminal
3. All commands below run in this console

```bash
# Update system packages
apt update && apt upgrade -y  # Ubuntu/Debian
# OR
yum update -y  # CentOS

# Install Docker & Docker Compose
apt install -y docker.io docker-compose git curl wget
# OR
yum install -y docker docker-compose git curl wget

# Start Docker service
systemctl start docker
systemctl enable docker

# Verify Docker installation
docker --version
docker-compose --version
```

**Time**: 15-20 minutes

**Acceptance**: Docker running, system updated, browser console working

---

### 1.3 Configure Firewall & Security Group

**Tencent Cloud Console** > **Security Groups**:

1. Go to **Lighthouse** > **Instances** > Select your instance
2. Click **Security Group** > **Modify Rules**
3. Add Inbound Rules:
   - HTTP (80) → 0.0.0.0/0
   - HTTPS (443) → 0.0.0.0/0
4. Click **Apply**

**Time**: 5-10 minutes

**Acceptance**: Ports 80 & 443 open in security group

---

## Phase 2: Docker Compose Setup (15-20 minutes)

### 2.1 Clone Repository from Git

```bash
# Navigate to home directory
cd ~

# Clone your repository (replace with your Git URL)
git clone https://github.com/<your-username>/<your-repo>.git asset-hub
cd asset-hub

# Verify repository structure
ls -la
```

**Time**: 5-10 minutes

**Acceptance**: Repository cloned successfully

---

### 2.2 Create Root-Level docker-compose.yml

```bash
# Navigate to project root
cd ~/asset-hub

# Create docker-compose.yml
cat > docker-compose.yml << 'EOF'
version: '3.8'

services:
  # Backend API (Go)
  backend:
    build:
      context: ./backend
      dockerfile: Dockerfile
    container_name: asset-hub-backend
    ports:
      - "3001:3001"
    env_file:
      - ./backend/.env.production
    depends_on:
      - redis
      - rabbitmq
    networks:
      - app-network
    restart: unless-stopped

  # Frontend (Next.js with Nginx)
  frontend:
    build:
      context: ./frontend
      dockerfile: Dockerfile
    container_name: asset-hub-frontend
    ports:
      - "80:80"
    depends_on:
      - backend
    networks:
      - app-network
    restart: unless-stopped

  # Redis (Cache)
  redis:
    image: redis:7-alpine
    container_name: asset-hub-redis
    ports:
      - "6379:6379"
    volumes:
      - redis-data:/data
    networks:
      - app-network
    restart: unless-stopped

  # RabbitMQ (Message Queue)
  rabbitmq:
    image: rabbitmq:3-management
    container_name: asset-hub-rabbitmq
    ports:
      - "5672:5672"
      - "15672:15672"  # Management UI
    environment:
      RABBITMQ_DEFAULT_USER: ${RABBITMQ_USER:-guest}
      RABBITMQ_DEFAULT_PASS: ${RABBITMQ_PASS:-guest}
    volumes:
      - rabbitmq-data:/var/lib/rabbitmq
    networks:
      - app-network
    restart: unless-stopped

networks:
  app-network:
    driver: bridge

volumes:
  redis-data:
  rabbitmq-data:
EOF

# Verify file created
cat docker-compose.yml
```

**Time**: 10-15 minutes

**Acceptance**: `docker-compose.yml` created at project root

---

### 2.3 Backend Dockerfile

```bash
# Navigate to backend directory
cd ~/asset-hub/backend

# Create Dockerfile
cat > Dockerfile << 'EOF'
# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Production stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy binary
COPY --from=builder /app/main .

# Expose port
EXPOSE 3001

# Run the application
CMD ["./main"]
EOF

# Verify file created
cat Dockerfile
```

**Time**: 5 minutes

**Acceptance**: Backend Dockerfile created

---

### 2.4 Frontend Dockerfile & Nginx Config

```bash
# Navigate to frontend directory
cd ~/asset-hub/frontend

# Create Dockerfile
cat > Dockerfile << 'EOF'
FROM node:18-alpine AS builder

WORKDIR /app
COPY package*.json ./
RUN npm install
COPY . .
RUN npm run build

FROM nginx:alpine

COPY --from=builder /app/.next ./.next
COPY --from=builder /app/public /public
COPY --from=builder /app/package.json /package.json
COPY nginx.conf /etc/nginx/conf.d/default.conf

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]
EOF

# Create nginx.conf
cat > nginx.conf << 'EOF'
server {
    listen 80;
    server_name _;
    
    root /app/.next;
    index index.html;
    
    location / {
        try_files $uri $uri/ @rewrite;
    }
    
    location @rewrite {
        rewrite ^(.*)$ /index.html last;
    }
    
    # API proxy to backend
    location /api {
        proxy_pass http://backend:3001;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_cache_bypass $http_upgrade;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
EOF

# Verify files created
ls -la Dockerfile nginx.conf
```

**Time**: 5-10 minutes

**Acceptance**: Frontend Dockerfile & nginx.conf created

---

### 2.5 Backend .env.production

```bash
# Navigate to backend directory
cd ~/asset-hub/backend

# Create production environment file
cat > .env.production << EOF
# Supabase
SUPABASE_URL=https://<your-project>.supabase.co
SUPABASE_ANON_KEY=<your-anon-key>
SUPABASE_SERVICE_KEY=<your-service-key>

# Redis (use service name for Docker networking)
REDIS_URL=redis://redis:6379

# RabbitMQ (use service name for Docker networking)
RABBITMQ_URL=amqp://guest:guest@rabbitmq:5672

# Server
SERVER_PORT=3001
SERVER_HOST=0.0.0.0

# Logging
LOG_LEVEL=info
EOF

# Verify file created
cat .env.production
```

**Time**: 5 minutes

**Acceptance**: `.env.production` file created with Docker networking

---

## Phase 3: Deploy All Services (15-20 minutes)

### 3.1 Build & Start All Services

```bash
# Navigate to project root
cd ~/asset-hub

# Build and start all services
docker-compose up -d --build

# Check status
docker-compose ps

# View logs
docker-compose logs -f
```

**Time**: 15-20 minutes

**Acceptance**: All 4 services running (backend, frontend, redis, rabbitmq)

---

### 3.2 Verify Services

```bash
# Check all containers are running
docker-compose ps

# Expected output:
# Name                    Command               State          Ports
# -------------------------------------------------------------------
# asset-hub-backend       ./main               Up      0.0.0.0:3001->3001/tcp
# asset-hub-frontend      nginx -g daemon off; Up      0.0.0.0:80->80/tcp
# asset-hub-redis         docker-entrypoint... Up      0.0.0.0:6379->6379/tcp
# asset-hub-rabbitmq      docker-entrypoint... Up      0.0.0.0:5672->5672/tcp, 0.0.0.0:15672->15672/tcp

# Test backend health
curl http://localhost:3001/health

# Test frontend
curl http://localhost

# Test RabbitMQ Management UI
curl http://localhost:15672
```

**Time**: 5-10 minutes

**Acceptance**: All services responding

---

## Phase 4: SSL Certificate (Optional, 15 minutes)

### 4.1 SSL Certificate (Let's Encrypt)

```bash
# Install Certbot
apt install -y certbot python3-certbot-nginx  # Ubuntu
# OR
yum install -y certbot python3-certbot-nginx  # CentOS

# Obtain certificate (replace with your domain)
certbot --nginx -d your-domain.com

# Follow prompts, enter email, accept terms

# Test auto-renewal
certbot renew --dry-run
```

**Time**: 10-15 minutes

**Acceptance**: SSL working, HTTPS accessible

---

## Phase 5: Final Testing (30-45 minutes)

### 5.1 Service Verification

```bash
# Test backend health
curl http://localhost/health

# Test assets endpoint
curl http://localhost/api/assets | jq

# Test login
curl -X POST http://localhost/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"demo@example.com","password":"password"}'
```

**Time**: 10-15 minutes

---

### 5.2 Frontend Testing

- [ ] Open `http://<lh-ip>` in browser
- [ ] Test login flow
- [ ] View dashboard
- [ ] Add asset to watchlist
- [ ] Remove asset from watchlist
- [ ] Test filters and sorting
- [ ] Test on mobile browser
- [ ] Check console for errors (F12)

**Time**: 10-15 minutes

---

### 5.3 Scheduler & Worker Verification

```bash
# Check backend logs for scheduler activity
docker-compose logs backend | grep -i scheduler

# Check for price fetches
docker-compose logs backend | grep -i "fetch"

# Check Redis cache
docker-compose exec redis redis-cli KEYS "*"

# Check RabbitMQ queues
docker-compose exec rabbitmq rabbitmqctl list_queues
```

**Time**: 5-10 minutes

**Acceptance**: Scheduler running, prices updating

---

## Phase 6: Documentation & Maintenance (15 minutes)

### 6.1 Deployment Documentation

Create `DEPLOYMENT.md` in repository:

```markdown
# Deployment Information

## URLs
- Frontend: http://<lh-ip> or https://your-domain.com
- Backend API: http://<lh-ip>:3001
- Health Check: http://<lh-ip>/health
- RabbitMQ Management: http://<lh-ip>:15672 (guest/guest)

## Services
- Backend: Docker container `asset-hub-backend`
- Frontend: Docker container `asset-hub-frontend`
- Redis: Docker container `asset-hub-redis`
- RabbitMQ: Docker container `asset-hub-rabbitmq`

## Environment
- Backend: `~/asset-hub/backend/.env.production`
- Logs: `docker-compose logs -f`

## Quick Commands

# Start all services
cd ~/asset-hub && docker-compose up -d

# Stop all services
cd ~/asset-hub && docker-compose down

# Restart specific service
cd ~/asset-hub && docker-compose restart backend

# View logs
cd ~/asset-hub && docker-compose logs -f

# Update deployment
cd ~/asset-hub && docker-compose up -d --build

# Remove all volumes
cd ~/asset-hub && docker-compose down -v
```

**Time**: 10-15 minutes

---

## Phase 7: Go Live! (5 minutes)

### 7.1 Final Checklist

- [ ] All services running (`docker-compose ps`)
- [ ] SSL certificate valid (if using)
- [ ] Environment variables secure
- [ ] Documentation complete
- [ ] Monitoring in place
- [ ] Backup procedure documented

### 7.2 Launch Announcement

```
🚀 MVP Live!

Frontend: http://<lh-ip>
Backend API: http://<lh-ip>:3001
Health Check: http://<lh-ip>/health
RabbitMQ Management: http://<lh-ip>:15672

Demo Credentials:
Email: demo@example.com
Password: password
```

---

## Quick Commands Reference

```bash
# Navigate to project
cd ~/asset-hub

# Start all services
docker-compose up -d

# Stop all services
docker-compose down

# Restart services
docker-compose restart

# View logs
docker-compose logs -f

# Update deployment
docker-compose up -d --build

# Remove volumes
docker-compose down -v

# Check status
docker-compose ps

# Execute command in container
docker-compose exec backend sh
```

---

## Troubleshooting

### Service won't start
```bash
# Check logs
docker-compose logs <service-name>

# Verify .env file
cat ~/asset-hub/backend/.env.production

# Check Docker is running
systemctl status docker
```

### Port already in use
```bash
# Check what's using port
netstat -tlnp | grep <port>

# Kill process (if needed)
kill -9 <PID>
```

### Container restart loop
```bash
# Check logs for errors
docker-compose logs backend

# Verify dependencies (Redis, RabbitMQ)
docker-compose ps
```

### Frontend can't connect to backend
```bash
# Check backend is running
docker-compose ps | grep backend

# Test backend directly
curl http://localhost:3001/health

# Check Docker network
docker-compose exec frontend ping backend
```

---

## Architecture Overview

```
┌─────────────────────────────────────────────────────────────┐
│                    Internet (Port 80/443)                   │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│              Frontend (Nginx - Port 80)                     │
│              - Next.js Static Files                         │
│              - API Proxy to Backend                         │
└─────────────────────────────────────────────────────────────┘
                              │
        ┌─────────────────────┴─────────────────────┐
        ▼                                           ▼
┌───────────────────────┐                 ┌───────────────────────┐
│    Backend (Go)       │                 │   RabbitMQ (Queue)    │
│    - API Endpoints    │                 │   - Message Queue     │
│    - Auth             │◄────────────────┤   - Scheduler Jobs    │
│    - Price Fetching   │                 └───────────────────────┘
└───────────────────────┘                           │
        │                                           ▼
        ▼                                   ┌───────────────────────┐
┌───────────────────────┐                 │   Redis (Cache)       │
│   Supabase (Cloud)    │                 │   - Price Cache       │
│   - Users             │                 │   - Session Store     │
│   - Assets            │                 └───────────────────────┘
│   - Watchlist         │
└───────────────────────┘
```

---

**Deployment Complete! 🎉**

**Next Steps**:
1. Monitor logs for first 24 hours
2. Set up external monitoring (UptimeRobot, Pingdom)
3. Plan for scaling (load balancer, multiple instances)
4. Implement CI/CD pipeline
5. Add more features from backlog
