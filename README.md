# tga

[tga] is a Go package for decoding and encoding TGA (Truevision TARGA) images.

* Decode: uncompressed and RLE image types `1`, `2`, `3`, `9`, `10`, `11`;
  bit depths `8`, `15`, `16`, `24`, `32`.
* Encode: grayscale, true-color (`16`/`24`/`32`), and paletted (`8`) output;
  optional RLE compression.
* TGA 2.0 read support:
  footer, extension/developer areas, metadata, and postage-stamp thumbnails.
* TGA 2.0 write support:
  footer, extension/developer areas, and metadata fields.
* Encode options: `PixelDepth`, `ColorMapDepth`, `OriginBottom`, `ImageID`.

Decode output types are specialized by format:

* `*image.Gray` for Gray8,
* `*image.Paletted` for indexed images,
* `*image.NRGBA` for true-color and Gray16.

TGA 2.0 premultiplied alpha metadata returns `*image.RGBA`.

> [!NOTE]  
> TGA has no stable magic bytes, so global registration via
> `image.RegisterFormat` can conflict with other decoders.
> Use direct `tga.Decode`/`tga.DecodeConfig` by default.
> If you still need `image.Decode`, opt in with blank import:
> `import _ "github.com/woozymasta/tga/register"`.

## Install

```sh
go get github.com/woozymasta/tga
```

## Usage

```go
import "github.com/woozymasta/tga"

// Decode (direct; no registration)
img, err := tga.Decode(r)
cfg, err := tga.DecodeConfig(r)

// To use image.Decode with TGA: import _ "github.com/woozymasta/tga/register"

// Decode with resource limits for untrusted input.
img, err := tga.DecodeWithOptions(r, tga.DecodeOptions{
  MaxPixels:       16 * 1024 * 1024,
  MaxDecodedBytes: 64 * 1024 * 1024,
})

// Decode TGA 2.0 metadata from untrusted input with explicit resource limits.
img, info, err := tga.DecodeWithMetadataOptions(readSeeker, tga.DecodeOptions{
  MaxPixels:        16 * 1024 * 1024,
  MaxDecodedBytes:  64 * 1024 * 1024,
  MaxMetadataBytes: 4 * 1024 * 1024,
})

// Encode
err := tga.Encode(w, img)

// Encode with RLE compression
err := tga.EncodeWithOptions(w, img, &tga.EncodeOptions{RLE: true})

// Encode true-color as 24-bit
err := tga.EncodeWithOptions(w, img, &tga.EncodeOptions{PixelDepth: 24})

// Encode true-color as 16-bit
err := tga.EncodeWithOptions(w, img, &tga.EncodeOptions{PixelDepth: 16})

// Encode paletted image with 32-bit palette entries
err := tga.EncodeWithOptions(w, palettedImg, &tga.EncodeOptions{ColorMapDepth: 32})

// Encode with TGA 2.0 metadata (footer + extension/developer areas)
err := tga.EncodeWithOptions(w, img, &tga.EncodeOptions{
  Metadata: &tga.TGA2Metadata{
    Author:    "WoozyMasta",
    Gamma:     2.2,
    Timestamp: time.Now(),
  },
})

// Encode with bottom-left origin and Image ID field
err := tga.EncodeWithOptions(w, img, &tga.EncodeOptions{
  OriginBottom: true,
  ImageID:      []byte("preview-id"),
})

// Set explicit TGA2 alpha-attribute semantics (advanced)
err := tga.EncodeWithOptions(w, img, &tga.EncodeOptions{
  Metadata: &tga.TGA2Metadata{
    AttributesType: 3,
  },
})
```

## Performance

Reference throughput for 1920×1080 images.
Values are median **MPix/s** across six samples on AMD Ryzen 9 5950X.

### Decode

Operation | Raw | RLE
--- | ---: | ---:
Gray8 | 14_992 | 697
TrueColor16 | 608 | 524
TrueColor24 | 2_314 | 528
TrueColor32 | 2_471 | 531

### Encode

Operation | Raw | RLE
--- | ---: | ---:
Gray8 | 762_258 | 1_403
TrueColor16 | 439 | 212
TrueColor24 | 6_962 | 303
TrueColor32 | 9_477 | 263

Encode benchmarks write to `io.Discard`; these values exclude file output costs.
Treat them as a local reference, not as a cross-machine performance target.

[tga]: https://pkg.go.dev/github.com/woozymasta/tga
