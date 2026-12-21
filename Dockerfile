FROM node:24-alpine AS ui
WORKDIR /ui
COPY frontend/package*.json ./
RUN npm ci --no-audit
COPY frontend/ ./
RUN npm run build

FROM golang:1.26.8-alpine AS build
WORKDIR /src
COPY backend/go.* ./
RUN go mod download
COPY backend/ ./
COPY --from=ui /ui/dist ./dist
RUN CGO_ENABLED=0 go build -trimpath -o /planner .

FROM scratch
COPY --from=build /planner /planner
USER 10001:10001
ENTRYPOINT ["/planner"]
