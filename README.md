# TinyAuth

Minimal authentication service with encrypted cookie sessions.

## Usage

Set required environment variables:
```bash
TINYAUTH_PASSWORD="your-password"
TINYAUTH_SECRET="your-secret-key"
```

## Docker Compose

```yaml
services:
  tinyauth:
    build: .
    environment:
      - TINYAUTH_PASSWORD=your-password
      - TINYAUTH_SECRET=your-secret-key
```

## Traefik

```yaml
services:
  tinyauth:
    build: .
    labels:
      - "traefik.enable=true"
      - "traefik.http.routers.auth.rule=Host(`auth.example.com`)"
      - "traefik.http.middlewares.auth.forwardauth.address=http://tinyauth:3000/verify"
      - "traefik.http.middlewares.auth.forwardauth.trustForwardHeader=true"
    environment:
      - TINYAUTH_PASSWORD=your-password
      - TINYAUTH_SECRET=your-secret-key

  app:
    image: nginx
    labels:
      - "traefik.http.routers.app.rule=Host(`app.example.com`)"
      - "traefik.http.routers.app.middlewares=auth"
```

## Caddy

```
app.example.com {
    forward_auth tinyauth:3000 {
        uri /verify
        copy_headers Cookie
    }
    reverse_proxy backend:8080
}

auth.example.com {
    reverse_proxy tinyauth:3000
}
```

## Nginx

```nginx
server {
    listen 80;
    server_name app.example.com;
    
    location /auth {
        internal;
        proxy_pass http://tinyauth:3000/verify;
        proxy_pass_request_body off;
        proxy_set_header Content-Length "";
        proxy_set_header Cookie $http_cookie;
    }
    
    location / {
        auth_request /auth;
        proxy_pass http://backend:8080;
    }
}

server {
    listen 80;
    server_name auth.example.com;
    location / {
        proxy_pass http://tinyauth:3000;
    }
}
```
