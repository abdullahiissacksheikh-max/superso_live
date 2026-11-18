// Independent local mirror of the uploader's raster limits and PNG normalization.
// Run from backend: go run ../brand-assets/sources/verify_uploads.go
package main
import("bytes";"fmt";"image";_ "image/jpeg";"image/png";"os";"path/filepath";_ "golang.org/x/image/webp")
func main(){root:="../brand-assets";count:=0
for _,dir:=range []string{"logos","backgrounds","founder","product-features"}{files,_:=filepath.Glob(filepath.Join(root,dir,"*"));for _,p:=range files{ext:=filepath.Ext(p);if ext!=".png"&&ext!=".webp"{continue};b,e:=os.ReadFile(p);if e!=nil{panic(e)};im,format,e:=image.Decode(bytes.NewReader(b));if e!=nil{panic(e)};w,h:=im.Bounds().Dx(),im.Bounds().Dy();if len(b)>2<<20||w>4096||h>4096||w*h>4000000{panic("input exceeds upload limit: "+p)};var normalized bytes.Buffer;if e=png.Encode(&normalized,im);e!=nil{panic(e)};if normalized.Len()>8<<20{panic("normalized output exceeds upload limit: "+p)};fmt.Printf("PASS %s %s %dx%d input=%d normalizedPNG=%d\n",filepath.Base(p),format,w,h,len(b),normalized.Len());count++}}
fmt.Printf("Verified %d uploadable rasters; no network/provider calls.\n",count)}
