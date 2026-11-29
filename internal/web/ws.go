package web

import (
	"context"
	"net/http"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"github.com/davidyusaku-13/sloop/internal/events"
)

const (
	// wsBuffer is how many events a client may fall behind before it's
	// disconnected and has to reconnect for a fresh snapshot.
	wsBuffer = 64
	// wsPingEvery keeps idle connections alive through proxies and lets
	// Sloop notice clients that went away without closing.
	wsPingEvery    = 30 * time.Second
	wsWriteTimeout = 10 * time.Second
)

// wsEvents are the event types sent to browsers. Login events stay
// internal until there are roles to decide who may see them.
var wsEvents = map[string]bool{
	events.CameraOnline:     true,
	events.CameraOffline:    true,
	events.CameraRestarting: true,
	events.StorageStatus:    true,
	events.StorageLow:       true,
	events.StorageOK:        true,
	events.StorageDeleted:   true,
}

// snapshotType is the first message on every connection: the full current
// state, which events then update.
const snapshotType = "snapshot"

type snapshotData struct {
	Cameras []cameraStatus `json:"cameras"`
	Storage any            `json:"storage"`
}

// websocket streams events to the browser. The library rejects requests
// whose Origin doesn't match the host, so other websites can't open a
// socket with the user's login cookie.
func (s *Server) websocket(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return // Accept has already answered the request
	}
	defer conn.CloseNow()

	// Subscribe before taking the snapshot, so no event falls in between.
	sub := s.bus.Subscribe(wsBuffer)
	defer sub.Close()

	// The browser sends nothing; CloseRead handles its pings and close
	// messages and cancels ctx when it goes away.
	ctx := conn.CloseRead(r.Context())

	snapshot := events.Event{
		Type: snapshotType,
		Time: time.Now(),
		Data: snapshotData{Cameras: s.cameraStatuses(), Storage: s.janitor.Status()},
	}
	if write(ctx, conn, snapshot) != nil {
		return
	}

	ping := time.NewTicker(wsPingEvery)
	defer ping.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ping.C:
			pctx, cancel := context.WithTimeout(ctx, wsWriteTimeout)
			err := conn.Ping(pctx)
			cancel()
			if err != nil {
				return
			}
		case e, ok := <-sub.C():
			if !ok {
				if sub.Lagged() {
					s.log.Warn("websocket client fell behind; asking it to reconnect")
					conn.Close(websocket.StatusTryAgainLater, "fell behind, reconnect for a fresh snapshot")
				}
				return
			}
			if !wsEvents[e.Type] {
				continue
			}
			if write(ctx, conn, e) != nil {
				return
			}
		}
	}
}

func write(ctx context.Context, conn *websocket.Conn, e events.Event) error {
	ctx, cancel := context.WithTimeout(ctx, wsWriteTimeout)
	defer cancel()
	return wsjson.Write(ctx, conn, e)
}
