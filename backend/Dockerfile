ARG GO_IMAGE=golang:1.22

FROM ${GO_IMAGE}

WORKDIR /app
ENV PATH="/usr/local/go/bin:${PATH}"

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /app/radiofreq-backend ./cmd/server

EXPOSE 8080

CMD ["/app/radiofreq-backend"]
