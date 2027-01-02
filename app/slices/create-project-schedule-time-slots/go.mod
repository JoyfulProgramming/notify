module notify/app/slices/create-project-schedule-time-slots

go 1.27.0

require notify/app/kit v0.0.0-00010101000000-000000000000

require (
	github.com/CAFxX/httpcompression v0.0.9 // indirect
	github.com/andybalholm/brotli v1.2.0 // indirect
	github.com/klauspost/compress v1.18.0 // indirect
	github.com/starfederation/datastar-go v1.2.2 // indirect
	github.com/valyala/bytebufferpool v1.0.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	notify/app/events v0.0.0-00010101000000-000000000000 // indirect
)

replace notify/app/events => ../../events

replace notify/app/kit => ../../kit
