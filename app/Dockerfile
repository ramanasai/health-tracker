# STAGE 1
FROM oven/bun:1.3

WORKDIR /app

COPY . /app

RUN bun install

# STAGE 2
FROM nginx:1.29.4

COPY --from=0 /app /usr/share/nginx/html

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]

