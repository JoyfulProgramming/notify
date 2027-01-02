module notify/app/cmd/notify

go 1.27.0

require (
	github.com/nats-io/nats-server/v2 v2.15.4
	github.com/nats-io/nats.go v1.56.0
	notify/app/events v0.0.0-00010101000000-000000000000
	notify/app/kit v0.0.0-00010101000000-000000000000
	notify/app/slices/create-project-colour-palette v0.0.0-00010101000000-000000000000
	notify/app/slices/create-project-schedule-options v0.0.0-00010101000000-000000000000
	notify/app/slices/create-project-schedule-time-slots v0.0.0-00010101000000-000000000000
	notify/app/slices/create-project-screen v0.0.0-00010101000000-000000000000
	notify/app/slices/create-project-settings-list v0.0.0-00010101000000-000000000000
)

require (
	github.com/CAFxX/httpcompression v0.0.9 // indirect
	github.com/andybalholm/brotli v1.2.0 // indirect
	github.com/antithesishq/antithesis-sdk-go v0.9.0-default-no-op // indirect
	github.com/google/go-tpm v0.9.8 // indirect
	github.com/klauspost/compress v1.21.0 // indirect
	github.com/minio/highwayhash v1.0.4 // indirect
	github.com/nats-io/jwt/v2 v2.9.1 // indirect
	github.com/nats-io/nkeys v0.5.1 // indirect
	github.com/nats-io/nuid v1.0.1 // indirect
	github.com/starfederation/datastar-go v1.2.2 // indirect
	github.com/valyala/bytebufferpool v1.0.0 // indirect
	golang.org/x/crypto v0.61.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/time v0.16.0 // indirect
)

replace (
	notify/app/events => ../../events
	notify/app/kit => ../../kit
)

replace notify/app/slices/create-project-colour-palette => ../../slices/create-project-colour-palette

replace notify/app/slices/create-project-schedule-options => ../../slices/create-project-schedule-options

replace notify/app/slices/create-project-schedule-time-slots => ../../slices/create-project-schedule-time-slots

replace notify/app/slices/create-project-screen => ../../slices/create-project-screen

replace notify/app/slices/create-project-settings-list => ../../slices/create-project-settings-list
