package asciiart

import (
	"net/http"
	"os"
)

func Style(w http.ResponseWriter, r *http.Request) {
	fileinfo, err := os.Stat(r.URL.Path[1:])
	if err != nil {
		RenderError(w,"500 internal server error",http.StatusInternalServerError)
		return
	}
	if fileinfo.IsDir() {
      RenderError(w,"403 forbidden error",http.StatusForbidden)
	  return
	}
	http.ServeFile(w,r,r.URL.Path)
}
