package main

import (
	"context"
	"encoding/base64"
	"encoding/json/v2"
	"strings"

	"github.com/egoist/mygo"
)

// notifyRef is the task a desktop notification points at. It is encoded into
// the notification ID so a click still opens the task after the app was
// relaunched from Notification Center.
type notifyRef struct {
	Directory string `json:"directory"`
	Session   string `json:"session"`
}

var notifyOpen = mygo.NewEvent[notifyRef]("openSession")

func notificationID(ref notifyRef) string {
	raw, err := json.Marshal(ref)
	if err != nil {
		return ""
	}
	return "mygo-work:" + base64.RawURLEncoding.EncodeToString(raw)
}

func parseNotificationID(id string) (notifyRef, bool) {
	encoded, ok := strings.CutPrefix(id, "mygo-work:")
	if !ok {
		return notifyRef{}, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return notifyRef{}, false
	}
	var ref notifyRef
	if json.Unmarshal(raw, &ref) != nil || ref.Directory == "" || ref.Session == "" {
		return notifyRef{}, false
	}
	return ref, true
}

// Notify shows a desktop notification for a task. The frontend decides when a
// task finished or needs attention; the host only owns delivery and the click
// target.
func (d *Desktop) Notify(title, body, directory, session string) error {
	if strings.TrimSpace(session) == "" || !mygo.NotificationsSupported() {
		return nil
	}
	title = strings.TrimSpace(title)
	if title == "" {
		title = "MyGo Work"
	}
	ref := notifyRef{Directory: directory, Session: session}
	note := mygo.NewNotification(mygo.NotificationOptions{
		ID:    notificationID(ref),
		Title: title,
		Body:  strings.TrimSpace(body),
		Group: "mygo-work",
	})
	return note.ShowContext(context.Background())
}

// Badge sets the Dock or taskbar badge to the number of tasks waiting in the
// inbox. Zero removes it.
func (d *Desktop) Badge(count int) {
	if count < 0 {
		count = 0
	}
	mygo.App.SetBadgeCount(count)
}

// OpenNotification opens the task a notification belongs to. It is registered
// with mygo.App.OnNotificationClick before the app runs, so a notification
// from an earlier run works too.
func (d *Desktop) OpenNotification(id string) {
	ref, ok := parseNotificationID(id)
	if !ok {
		return
	}
	d.windowMu.Lock()
	window := d.window
	if window == nil {
		d.pendingOpen = &ref
	}
	d.windowMu.Unlock()
	if window == nil {
		return
	}
	window.Focus()
	_ = notifyOpen.Emit(window, ref)
}

// attachWindow sends a notification click that arrived before the window
// existed to the page once the window is available.
func (d *Desktop) attachWindow(window *mygo.Window) {
	d.windowMu.Lock()
	d.window = window
	pending := d.pendingOpen
	d.pendingOpen = nil
	d.windowMu.Unlock()
	if pending != nil {
		_ = notifyOpen.Emit(window, *pending)
	}
}
