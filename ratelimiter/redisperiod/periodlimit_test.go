package redisperiod

import (
	"reflect"
	"testing"
	"time"
)

func Test_subAfterOfDay(t *testing.T) {
	type args struct {
		t    time.Time
		days int
	}
	now := time.Now()
	tests := []struct {
		name string
		args args
		want time.Duration
	}{
		{
			args: args{t: time.Date(2023, 05, 05, 19, 0, 0, 0, now.Location()), days: 1},
			want: time.Duration(5 * time.Hour),
		},
		{
			args: args{t: time.Date(2023, 05, 05, 19, 30, 0, 0, now.Location()), days: 1},
			want: time.Duration(5*time.Hour - 30*time.Minute),
		},
		{
			args: args{t: time.Date(2023, 05, 05, 19, 30, 0, 0, now.Location()), days: 0},
			want: time.Duration(0),
		},
		{
			args: args{t: time.Date(2023, 05, 05, 19, 30, 0, 0, now.Location()), days: 2},
			want: time.Duration(5*time.Hour - 30*time.Minute + 24*time.Hour),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := subAfterOfDay(tt.args.t, tt.args.days); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("subAfterOfDay() = %v, want %v", got, tt.want)
			}
		})
	}
}
