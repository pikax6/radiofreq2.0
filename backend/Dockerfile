ARG GO_IMAGE=golang:1.22

FROM ${GO_IMAGE}

WORKDIR /app
ENV PATH="/usr/local/go/bin:${PATH}"

RUN apt-get -o Acquire::Retries=5 update \
  && apt-get install -y --no-install-recommends -o Acquire::Retries=5 python3 python3-pip antiword \
  && pip3 install --break-system-packages --no-cache-dir 'markitdown[pdf,docx]' \
  && rm -rf /var/lib/apt/lists/*

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /app/radiofreq-backend ./cmd/server

EXPOSE 8080

CMD ["/app/radiofreq-backend"]
