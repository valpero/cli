BIN     := valpero
VERSION := 1.0.0
LDFLAGS := -ldflags="-s -w"
OUTDIR  := dist

.PHONY: all clean linux mac windows

all: linux mac windows

linux:
	mkdir -p $(OUTDIR)
	GOOS=linux  GOARCH=amd64  go build $(LDFLAGS) -o $(OUTDIR)/$(BIN)-linux-amd64   .
	GOOS=linux  GOARCH=arm64  go build $(LDFLAGS) -o $(OUTDIR)/$(BIN)-linux-arm64   .

mac:
	mkdir -p $(OUTDIR)
	GOOS=darwin GOARCH=amd64  go build $(LDFLAGS) -o $(OUTDIR)/$(BIN)-darwin-amd64  .
	GOOS=darwin GOARCH=arm64  go build $(LDFLAGS) -o $(OUTDIR)/$(BIN)-darwin-arm64  .

windows:
	mkdir -p $(OUTDIR)
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $(OUTDIR)/$(BIN)-windows-amd64.exe .

clean:
	rm -rf $(OUTDIR)

# Copy binaries to backend/static/cli/ for serving
deploy: all
	mkdir -p ../backend/static/cli
	cp $(OUTDIR)/$(BIN)-linux-amd64  ../backend/static/cli/
	cp $(OUTDIR)/$(BIN)-linux-arm64  ../backend/static/cli/
	cp $(OUTDIR)/$(BIN)-darwin-amd64 ../backend/static/cli/
	cp $(OUTDIR)/$(BIN)-darwin-arm64 ../backend/static/cli/
	cp $(OUTDIR)/$(BIN)-windows-amd64.exe ../backend/static/cli/
	cp install.sh ../backend/static/cli/install.sh
