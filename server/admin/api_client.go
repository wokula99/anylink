package admin

import (
    "encoding/json"
    "net/http"

    "github.com/bjdgyc/anylink/base"
    "github.com/bjdgyc/anylink/dbdata"
)

func ClientList(w http.ResponseWriter, r *http.Request) {
    var clients []dbdata.ClientDevice
    err := dbdata.Find(&clients, 0, 0)
    if err != nil && !dbdata.CheckErrNotFound(err) {
        RespError(w, RespInternalErr, err)
        return
    }
    RespSucess(w, map[string]interface{}{"count": len(clients), "datas": clients})
}

func ClientAuthorize(w http.ResponseWriter, r *http.Request) {
    _ = r.ParseForm()
    uuid := r.FormValue("uuid")
    if uuid == "" {
        RespError(w, RespParamErr, "uuid required")
        return
    }
    if err := dbdata.UpdateClientStatus(uuid, "authorized"); err != nil {
        RespError(w, RespInternalErr, err)
        return
    }
    RespSucess(w, nil)
}

func ClientRevoke(w http.ResponseWriter, r *http.Request) {
    _ = r.ParseForm()
    uuid := r.FormValue("uuid")
    if uuid == "" {
        RespError(w, RespParamErr, "uuid required")
        return
    }
    if err := dbdata.UpdateClientStatus(uuid, "revoked"); err != nil {
        RespError(w, RespInternalErr, err)
        return
    }
    RespSucess(w, nil)
}

// helper for admin UI JSON responses when used directly
func init() {
    base.Info("admin client api loaded")
}
