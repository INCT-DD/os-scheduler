package env

import (
	"testing"
	"time"
)

func TestGetInt(t *testing.T) {
	type args struct {
		name         string
		defaultValue int
	}
	tests := []struct {
		name string
		args args
		want int
	}{
		{"test_getint_", args{name: "MONGO_PORT", defaultValue: 10}, 10},
		{"test_getint_", args{name: "MONGO_PORT", defaultValue: 5}, 5},
		{"test_getint_", args{name: "MONGO_PORT", defaultValue: 2}, 2},
		{"test_getint_", args{name: "MONGO_PORT", defaultValue: -100}, -100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetInt(tt.args.name, tt.args.defaultValue); got != tt.want {
				t.Errorf("GetInt() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetDuration(t *testing.T) {
	type args struct {
		key string
		def time.Duration
		val string
		set bool
	}

	tests := []struct {
		name string
		args args
		want time.Duration
	}{
		{
			name: "unset_uses_default",
			args: args{key: "MONGO_TIME", def: 2 * time.Second, set: false},
			want: 2 * time.Second,
		},
		{
			name: "numeric_ms",
			args: args{key: "MONGO_TIME", def: 0, val: "1500", set: true},
			want: 1500 * time.Millisecond,
		},
		{
			name: "zero_ms",
			args: args{key: "MONGO_TIME", def: time.Second, val: "0", set: true},
			want: 0,
		},
		{
			name: "with_unit_seconds",
			args: args{key: "MONGO_TIME", def: 0, val: "2s", set: true},
			want: 2 * time.Second,
		},
		{
			name: "with_unit_milliseconds",
			args: args{key: "MONGO_TIME", def: 0, val: "750ms", set: true},
			want: 750 * time.Millisecond,
		},
		{
			name: "with_spaces_trimmed",
			args: args{key: "MONGO_TIME", def: 0, val: "  3s  ", set: true},
			want: 3 * time.Second,
		},
		{
			name: "invalid_falls_back_to_default",
			args: args{key: "MONGO_TIME", def: 60 * time.Second, val: "abc", set: true},
			want: 60 * time.Second,
		},
		{
			name: "negative_ms_allowed",
			args: args{key: "MONGO_TIME", def: 0, val: "-500", set: true},
			want: -500 * time.Millisecond,
		},
	}

	for _, tt := range tests {
		// sem t.Parallel, pois usamos t.Setenv
		if tt.args.set {
			t.Setenv(tt.args.key, tt.args.val)
		} else {
			t.Setenv(tt.args.key, "")
		}
		got := GetDuration(tt.args.key, tt.args.def)
		if got != tt.want {
			t.Fatalf("%s: GetDuration(%q) = %v, want %v", tt.name, tt.args.val, got, tt.want)
		}
	}
}

func TestGetString(t *testing.T) {
	type args struct {
		name         string
		defaultValue string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{"test_getstring_", args{name: "MONGO_USER",
			defaultValue: "mongo-user"}, "mongo-user"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetString(tt.args.name, tt.args.defaultValue); got != tt.want {
				t.Errorf("GetString() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetBool(t *testing.T) {
	type args struct {
		name         string
		defaultValue bool
	}
	tests := []struct {
		name string
		args args
		want bool
	}{
		{"test_getstring_", args{name: "MONGO_DB_EXIST",
			defaultValue: true}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetBool(tt.args.name, tt.args.defaultValue); got != tt.want {
				t.Errorf("GetBool() = %v, want %v", got, tt.want)
			}
		})
	}
}
