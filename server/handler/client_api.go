package handler

import (
    "encoding/json"
    "io"
    "net/http"
    "strings"
    "time"

    "github.com/bjdgyc/anylink/base"
    "github.com/bjdgyc/anylink/dbdata"
)

type clientRegisterReq struct {
    ClientUUID string `json:"client_uuid"`
    UniqueId   string `json:"unique_id"`
    Hostname   string `json:"hostname"`
    OS         string `json:"os"`
    Mac        string `json:"mac"`
    IP         string `json:"ip"`
    Info       string `json:"info"`
}

func RegisterClient(w http.ResponseWriter, r *http.Request) {
    body, err := io.ReadAll(r.Body)
    if err != nil {
        w.WriteHeader(http.StatusBadRequest)
        return
    }
    defer r.Body.Close()

    var req clientRegisterReq
    if err := json.Unmarshal(body, &req); err != nil {
        w.WriteHeader(http.StatusBadRequest)
        return
    }

    uuid := strings.TrimSpace(req.ClientUUID)
    if uuid == "" {
        uuid = strings.TrimSpace(req.UniqueId)
    }

    cd := &dbdata.ClientDevice{
        ClientUUID: uuid,
        Hostname:   req.Hostname,
        OS:         req.OS,
        Mac:        req.Mac,
        IP:         req.IP,
        Info:       req.Info,
        Status:     "pending",
        CreatedAt:  time.Now(),
    }

    // Insert or update: try Add, if exists then update status/fields
    if err := dbdata.AddClientDevice(cd); err != nil {
        // try update existing by client_uuid or mac
        if uuid != "" {
            _ = dbdata.Update("ClientUUID", uuid, cd)
        } else if cd.Mac != "" {
            _ = dbdata.Update("Mac", cd.Mac, cd)
        }
    }

    resp := map[string]string{"client_uuid": cd.ClientUUID, "status": cd.Status}
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(resp)
}

func GetClient(w http.ResponseWriter, r *http.Request) {
    // expected path: /api/clients/{uuid}
    parts := strings.Split(r.URL.Path, "/")
    if len(parts) < 4 {
        w.WriteHeader(http.StatusBadRequest)
        return
    }
    uuid := parts[3]
    cd, err := dbdata.GetClientDeviceByUUID(uuid)
    if err != nil {
        base.Error(err)
        w.WriteHeader(http.StatusNotFound)
        json.NewEncoder(w).Encode(map[string]string{"error": "not found"})
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(cd)
}
