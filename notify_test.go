package main

import "testing"

func TestNotificationIDRoundTrip(t *testing.T) {
	want := notifyRef{Directory: "/tmp/a path/with space", Session: "ses_01J/中文"}
	got, ok := parseNotificationID(notificationID(want))
	if !ok {
		t.Fatal("notification ID did not parse")
	}
	if got != want {
		t.Fatalf("parseNotificationID() = %+v, want %+v", got, want)
	}
}

func TestParseNotificationIDRejectsInvalid(t *testing.T) {
	cases := map[string]string{
		"empty":          "",
		"foreign":        "other-app:abc",
		"missing prefix": "mygo-work",
		"bad base64":     "mygo-work:%%%",
		"missing fields": notificationID(notifyRef{}),
		"bad json":       "mygo-work:" + "bm90LWpzb24",
	}
	for name, id := range cases {
		t.Run(name, func(t *testing.T) {
			if _, ok := parseNotificationID(id); ok {
				t.Fatalf("parseNotificationID(%q) unexpectedly succeeded", id)
			}
		})
	}
}
