package utils

import (
	"encoding/json"
	"io"
	"net/http"
)

func ParseBody(r *http.Request, x interface{}) { /*1. Membuat func ParseBody
	2. (r *http.Request) menerima request dari client
	3. (x interface{}) Menampung struct hasil dari parsing Json dan bertipe flexible karena kurung kurawal kosong {}*/
	if body, err := io.ReadAll(r.Body); err == nil { //Membuat if condition jika true akan mengembalikan semua isi dari r.Body di postman bagian Body request. Penulisan baku tidak bisa diubah pada io.ReadAll(Nama_Parameter.Body)
		if err := json.Unmarshal([]byte(body), x); err != nil { //Fungsi dari json.Unmarshall untuk mengembalikan dari json ke struct pada parameter x
			return
		}
	}
}
