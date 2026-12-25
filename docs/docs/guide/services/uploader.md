# Uploader

This service uses TUS protocol to enable fast resumable and multi-part upload of big files.
It provides an easy interface for plug-in whatever data store and locker you want to implement.
Amazon S3 and Google Cloud Storage backends are supported. Register the OSS provider before
the uploader, and register the global ORM engine before using the Redis locker.

Register the service into your `main.go` file:
```go
import tusd "github.com/tus/tusd/v2/pkg/handler"

registry.ServiceProviderUploader(tusd.Config{BasePath: "/files/"}, locker.GetRedisLocker)
```

Access the service:
```go
service.DI().Uploader()
```

Hitrix also provides REST uploader controller which you can register all handler methods in your
router:

```go
var uploaderController *hitrixController.UploaderController
uploaderGroup := ginEngine.Group("/files/")
uploaderGroup.Use(middleware.AuthorizeWithHeaderStrict())
{
	uploaderGroup.POST("", uploaderController.PostFileAction)
	uploaderGroup.HEAD(":id", uploaderController.HeadFile)
	uploaderGroup.PATCH(":id", uploaderController.PatchFile)
	uploaderGroup.GET(":id", uploaderController.GetFileAction)
	uploaderGroup.DELETE(":id", uploaderController.DeleteFile)
}
```

Also you need bucket name in config:

````yml
uploader:
  bucket: media
````

## SDK compatibility

The uploader uses `github.com/tus/tusd/v2`. Applications that pass a `tusd.Config`,
consume upload events, or implement a custom locker must update their imports to
`github.com/tus/tusd/v2/pkg/handler`.

Custom locks implement `Lock(ctx context.Context, requestRelease func()) error`.
The Redis locker propagates cancellation and asks the current upload holder to
release its lock when another request needs the same upload.

S3 backends now use `*github.com/aws/aws-sdk-go-v2/service/s3.Client`.
Google Cloud Storage backends use `*cloud.google.com/go/storage.Client`.
