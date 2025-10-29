# Deployment Guide

This guide covers different deployment strategies for the E-Commerce Backend API.

## Table of Contents

1. [Local Development](#local-development)
2. [Docker Deployment](#docker-deployment)
3. [Production Deployment](#production-deployment)
4. [Database Setup](#database-setup)
5. [Environment Configuration](#environment-configuration)
6. [Monitoring and Logging](#monitoring-and-logging)
7. [Security Considerations](#security-considerations)

## Local Development

### Prerequisites

- Go 1.21 or later
- PostgreSQL 13+
- Redis 6+ (optional, for caching)
- Make (for using Makefile commands)

### Setup Steps

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd ecommerce-backend
   ```

2. **Install dependencies**
   ```bash
   make deps
   ```

3. **Set up environment variables**
   ```bash
   cp .env.example .env
   # Edit .env with your local configuration
   ```

4. **Start PostgreSQL and Redis**
   ```bash
   # Using Docker
   docker run -d --name postgres -p 5432:5432 -e POSTGRES_PASSWORD=password postgres:15
   docker run -d --name redis -p 6379:6379 redis:7-alpine
   ```

5. **Run database migrations**
   ```bash
   make migrate-up
   ```

6. **Seed the database (optional)**
   ```bash
   make seed-data
   ```

7. **Start the application**
   ```bash
   make run
   ```

The API will be available at `http://localhost:8080`.

## Docker Deployment

### Development with Docker Compose

1. **Start all services**
   ```bash
   make run-docker
   # or
   docker-compose up --build
   ```

2. **Run in background**
   ```bash
   make run-docker-bg
   # or
   docker-compose up -d --build
   ```

3. **View logs**
   ```bash
   make logs-docker
   # or
   docker-compose logs -f
   ```

4. **Stop services**
   ```bash
   make stop-docker
   # or
   docker-compose down
   ```

### Production Docker Setup

1. **Build production image**
   ```bash
   docker build -f docker/Dockerfile -t ecommerce-api:latest .
   ```

2. **Run with production configuration**
   ```bash
   docker run -d \
     --name ecommerce-api \
     -p 8080:8080 \
     -e DB_HOST=your-db-host \
     -e DB_PASSWORD=your-secure-password \
     -e JWT_SECRET=your-super-secret-jwt-key \
     -e ENVIRONMENT=production \
     ecommerce-api:latest
   ```

## Production Deployment

### Cloud Deployment Options

#### 1. AWS ECS/Fargate

```yaml
# ecs-task-definition.json
{
  "family": "ecommerce-api",
  "networkMode": "awsvpc",
  "requiresCompatibilities": ["FARGATE"],
  "cpu": "512",
  "memory": "1024",
  "executionRoleArn": "arn:aws:iam::account:role/ecsTaskExecutionRole",
  "containerDefinitions": [
    {
      "name": "ecommerce-api",
      "image": "your-account.dkr.ecr.region.amazonaws.com/ecommerce-api:latest",
      "portMappings": [
        {
          "containerPort": 8080,
          "protocol": "tcp"
        }
      ],
      "environment": [
        {
          "name": "ENVIRONMENT",
          "value": "production"
        }
      ],
      "secrets": [
        {
          "name": "DB_PASSWORD",
          "valueFrom": "arn:aws:secretsmanager:region:account:secret:db-password"
        },
        {
          "name": "JWT_SECRET",
          "valueFrom": "arn:aws:secretsmanager:region:account:secret:jwt-secret"
        }
      ],
      "logConfiguration": {
        "logDriver": "awslogs",
        "options": {
          "awslogs-group": "/ecs/ecommerce-api",
          "awslogs-region": "us-west-2",
          "awslogs-stream-prefix": "ecs"
        }
      }
    }
  ]
}
```

#### 2. Kubernetes Deployment

```yaml
# k8s-deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: ecommerce-api
spec:
  replicas: 3
  selector:
    matchLabels:
      app: ecommerce-api
  template:
    metadata:
      labels:
        app: ecommerce-api
    spec:
      containers:
      - name: ecommerce-api
        image: ecommerce-api:latest
        ports:
        - containerPort: 8080
        env:
        - name: ENVIRONMENT
          value: "production"
        - name: DB_HOST
          valueFrom:
            secretKeyRef:
              name: db-secret
              key: host
        - name: DB_PASSWORD
          valueFrom:
            secretKeyRef:
              name: db-secret
              key: password
        - name: JWT_SECRET
          valueFrom:
            secretKeyRef:
              name: jwt-secret
              key: secret
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /ready
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
        resources:
          requests:
            memory: "256Mi"
            cpu: "250m"
          limits:
            memory: "512Mi"
            cpu: "500m"
---
apiVersion: v1
kind: Service
metadata:
  name: ecommerce-api-service
spec:
  selector:
    app: ecommerce-api
  ports:
  - protocol: TCP
    port: 80
    targetPort: 8080
  type: LoadBalancer
```

#### 3. Google Cloud Run

```yaml
# cloudrun-service.yaml
apiVersion: serving.knative.dev/v1
kind: Service
metadata:
  name: ecommerce-api
  annotations:
    run.googleapis.com/ingress: all
spec:
  template:
    metadata:
      annotations:
        autoscaling.knative.dev/maxScale: "10"
        run.googleapis.com/cpu-throttling: "false"
    spec:
      containerConcurrency: 100
      containers:
      - image: gcr.io/project-id/ecommerce-api:latest
        ports:
        - containerPort: 8080
        env:
        - name: ENVIRONMENT
          value: "production"
        - name: DB_HOST
          valueFrom:
            secretKeyRef:
              name: db-config
              key: host
        resources:
          limits:
            cpu: "1"
            memory: "512Mi"
```

## Database Setup

### PostgreSQL Configuration

#### Production Database Setup

1. **Create database and user**
   ```sql
   CREATE DATABASE ecommerce_db;
   CREATE USER ecommerce_user WITH ENCRYPTED PASSWORD 'secure_password';
   GRANT ALL PRIVILEGES ON DATABASE ecommerce_db TO ecommerce_user;
   ```

2. **Configure connection pooling**
   ```bash
   # Using PgBouncer
   docker run -d \
     --name pgbouncer \
     -p 6432:6432 \
     -e DATABASES_HOST=your-postgres-host \
     -e DATABASES_PORT=5432 \
     -e DATABASES_USER=ecommerce_user \
     -e DATABASES_PASSWORD=secure_password \
     -e DATABASES_DBNAME=ecommerce_db \
     pgbouncer/pgbouncer:latest
   ```

#### Database Migrations

```bash
# Install migrate tool
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Run migrations
migrate -path migrations -database "postgres://user:password@host:port/dbname?sslmode=require" up

# Rollback migrations
migrate -path migrations -database "postgres://user:password@host:port/dbname?sslmode=require" down 1
```

### Redis Configuration

```bash
# Production Redis with persistence
docker run -d \
  --name redis \
  -p 6379:6379 \
  -v redis-data:/data \
  redis:7-alpine redis-server --appendonly yes --requirepass your-redis-password
```

## Environment Configuration

### Production Environment Variables

```bash
# Database
DB_HOST=your-production-db-host
DB_PORT=5432
DB_USER=ecommerce_user
DB_PASSWORD=your-secure-db-password
DB_NAME=ecommerce_db
DB_SSL_MODE=require

# Redis
REDIS_HOST=your-redis-host
REDIS_PORT=6379
REDIS_PASSWORD=your-redis-password
REDIS_DB=0

# JWT
JWT_SECRET=your-super-secure-jwt-secret-at-least-32-characters
JWT_EXPIRY=24h

# Server
API_PORT=8080
ENVIRONMENT=production

# Third-party APIs
STRIPE_SECRET_KEY=sk_live_your_stripe_secret_key
STRIPE_PUBLISHABLE_KEY=pk_live_your_stripe_publishable_key

# Logging
LOG_LEVEL=info
LOG_FORMAT=json

# Rate Limiting
RATE_LIMIT_REQUESTS=1000
RATE_LIMIT_WINDOW=1m
```

### Security Best Practices

1. **Use environment-specific secrets management**
   - AWS Secrets Manager
   - Azure Key Vault
   - Google Secret Manager
   - HashiCorp Vault

2. **Database security**
   - Use SSL/TLS connections
   - Implement connection pooling
   - Regular backups and point-in-time recovery

3. **API security**
   - Use HTTPS in production
   - Implement rate limiting
   - Add request validation
   - Use secure headers

## Monitoring and Logging

### Prometheus Metrics

The application exposes metrics at `/metrics` endpoint:

```bash
# Example metrics
http_requests_total{method="GET",status="200"} 1000
http_request_duration_seconds{method="GET",quantile="0.5"} 0.1
database_connections_active 5
```

### Grafana Dashboard

Import the provided dashboard configuration:

```json
{
  "dashboard": {
    "title": "E-Commerce API Dashboard",
    "panels": [
      {
        "title": "Request Rate",
        "type": "graph",
        "targets": [
          {
            "expr": "rate(http_requests_total[5m])",
            "legendFormat": "{{method}} {{status}}"
          }
        ]
      },
      {
        "title": "Response Time",
        "type": "graph",
        "targets": [
          {
            "expr": "histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))",
            "legendFormat": "95th percentile"
          }
        ]
      }
    ]
  }
}
```

### Centralized Logging

#### ELK Stack Setup

```yaml
# docker-compose.elk.yml
version: '3.8'
services:
  elasticsearch:
    image: docker.elastic.co/elasticsearch/elasticsearch:8.5.0
    environment:
      - discovery.type=single-node
      - xpack.security.enabled=false
    ports:
      - "9200:9200"

  logstash:
    image: docker.elastic.co/logstash/logstash:8.5.0
    volumes:
      - ./logstash.conf:/usr/share/logstash/pipeline/logstash.conf
    ports:
      - "5044:5044"

  kibana:
    image: docker.elastic.co/kibana/kibana:8.5.0
    ports:
      - "5601:5601"
    environment:
      - ELASTICSEARCH_HOSTS=http://elasticsearch:9200
```

## Load Balancing

### Nginx Configuration

```nginx
upstream api_backend {
    least_conn;
    server api1:8080 max_fails=3 fail_timeout=30s;
    server api2:8080 max_fails=3 fail_timeout=30s;
    server api3:8080 max_fails=3 fail_timeout=30s;
}

server {
    listen 80;
    server_name api.yourdomain.com;
    
    location / {
        proxy_pass http://api_backend;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        
        # Health check
        proxy_next_upstream error timeout invalid_header http_500 http_502 http_503 http_504;
        proxy_connect_timeout 5s;
        proxy_send_timeout 10s;
        proxy_read_timeout 10s;
    }
}
```

## Backup and Recovery

### Database Backups

```bash
# Automated backup script
#!/bin/bash
BACKUP_DIR="/backups"
DATE=$(date +%Y%m%d_%H%M%S)
DB_NAME="ecommerce_db"

# Create backup
pg_dump -h $DB_HOST -U $DB_USER -d $DB_NAME | gzip > $BACKUP_DIR/backup_$DATE.sql.gz

# Keep only last 7 days of backups
find $BACKUP_DIR -name "backup_*.sql.gz" -mtime +7 -delete

# Upload to S3 (optional)
aws s3 cp $BACKUP_DIR/backup_$DATE.sql.gz s3://your-backup-bucket/
```

### Disaster Recovery

1. **Database replication**
   - Set up read replicas
   - Configure automatic failover

2. **Application redundancy**
   - Deploy across multiple availability zones
   - Use auto-scaling groups

3. **Data backup strategy**
   - Regular automated backups
   - Cross-region backup replication
   - Test restore procedures regularly

## Performance Optimization

### Database Optimization

```sql
-- Create indexes for frequently queried columns
CREATE INDEX CONCURRENTLY idx_products_category_price ON products(category_id, price);
CREATE INDEX CONCURRENTLY idx_orders_user_created ON orders(user_id, created_at);
CREATE INDEX CONCURRENTLY idx_order_items_product ON order_items(product_id);

-- Analyze query performance
EXPLAIN ANALYZE SELECT * FROM products WHERE category_id = $1 AND price BETWEEN $2 AND $3;
```

### Application Optimization

1. **Connection pooling**
   - Configure appropriate pool sizes
   - Monitor connection usage

2. **Caching strategy**
   - Implement Redis caching for frequently accessed data
   - Use appropriate cache TTL values

3. **Query optimization**
   - Use prepared statements
   - Implement pagination
   - Avoid N+1 queries

## Troubleshooting

### Common Issues

1. **Database connection issues**
   ```bash
   # Check database connectivity
   pg_isready -h $DB_HOST -p $DB_PORT -U $DB_USER
   
   # Check connection pool status
   curl http://localhost:8080/health
   ```

2. **Memory issues**
   ```bash
   # Monitor memory usage
   docker stats ecommerce-api
   
   # Check for memory leaks
   go tool pprof http://localhost:8080/debug/pprof/heap
   ```

3. **Performance issues**
   ```bash
   # Profile CPU usage
   go tool pprof http://localhost:8080/debug/pprof/profile
   
   # Check slow queries
   tail -f /var/log/postgresql/postgresql.log | grep "slow query"
   ```

### Health Checks

The application provides health check endpoints:

- `/health` - Overall application health
- `/ready` - Readiness for traffic
- `/metrics` - Prometheus metrics

Monitor these endpoints to ensure application health in production.