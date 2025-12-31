package sentry

import (
	"testing"

	"github.com/getsentry/sentry-go"
)

func BenchmarkBeforeSend(b *testing.B) {
	config := &Config{
		IgnoreEventsError: &IgnoreEventsError{
			Switch: true,
			Regexp: []string{
				"context canceled",
			},
		},
	}
	e := &sentry.Event{
		Extra: map[string]any{
			"error": "GetNotifyRecords error: connection(172.17.192.178:3717[-280290]) failed to write: context canceled",
		},
	}
	h := &sentry.EventHint{}
	fn := config.IgnoreEventsErrorsLoadRegexp().BeforeSend()
	for i := 0; i < b.N; i++ {
		fn(e, h)
	}
}

func TestConfig_IgnoreEventsErrorsSwitch(t *testing.T) {
	type fields struct {
		IgnoreEventsError *IgnoreEventsError
	}
	tests := []struct {
		name   string
		fields fields
		want   bool
	}{
		{
			name:   "test1",
			fields: fields{IgnoreEventsError: &IgnoreEventsError{Switch: false}},
			want:   false,
		},
		{
			name:   "test2",
			fields: fields{IgnoreEventsError: &IgnoreEventsError{Switch: true}},
			want:   false,
		},
		{
			name:   "test3",
			fields: fields{IgnoreEventsError: nil},
			want:   false,
		},
		{
			name:   "test4",
			fields: fields{IgnoreEventsError: &IgnoreEventsError{Switch: true, Regexp: nil}},
			want:   false,
		},
		{
			name:   "test5",
			fields: fields{IgnoreEventsError: &IgnoreEventsError{Switch: true, Regexp: []string{"aaa"}}},
			want:   true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &Config{
				IgnoreEventsError: tt.fields.IgnoreEventsError,
			}
			if got := cfg.IgnoreEventsErrorsSwitch(); got != tt.want {
				t.Errorf("Config.IgnoreEventsErrorsSwitch() = %v, want %v", got, tt.want)
			}
		})
	}
}
