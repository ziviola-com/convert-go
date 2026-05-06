# convert-go

Official Go SDK for the [Ziviola](https://ziviola.com) Convert API — convert documents to PDF.

## Requirements

- Go 1.21+

## Installation

```bash
go get github.com/ziviola-com/convert-go
```

## Quick Start

```go
import "github.com/ziviola-com/convert-go/convert"

client, err := convert.NewClient() // reads ZIVIOLA_CONVERT_API_KEY
if err != nil {
    log.Fatal(err)
}

pdf, err := client.Convert(ctx, "document.docx", nil)
os.WriteFile("output.pdf", pdf, 0644)
```

## Async Jobs

```go
job, _ := client.CreateJob(ctx)
job.AttachFile("doc1.docx")
handle, _ := job.Start(ctx)
result, _ := handle.Wait(ctx)
```

## Webhook Verification

```go
import "github.com/ziviola-com/convert-go/internal/core"

err := core.VerifyWebhookSignature(payload, signature, secret, 300)
```

## Environment Variables

| Variable | Description |
|---|---|
| `ZIVIOLA_CONVERT_API_KEY` | Your Ziviola API key |

## License

MIT
