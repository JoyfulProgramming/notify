module notify/app/kit

go 1.27.0

require (
	github.com/andybalholm/brotli v1.2.0
	github.com/starfederation/datastar-go v1.2.2
	golang.org/x/net v0.65.0
	notify/app/events v0.0.0-00010101000000-000000000000
)

require (
	github.com/CAFxX/httpcompression v0.0.9 // indirect
	github.com/klauspost/compress v1.18.0 // indirect
	github.com/valyala/bytebufferpool v1.0.0 // indirect
)

replace notify/app/events => ../events
