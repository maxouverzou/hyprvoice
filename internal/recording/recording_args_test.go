package recording

import (
	"reflect"
	"testing"
)

func TestBuildPwRecordArgsRawPCM(t *testing.T) {
	// Without --raw, stdout defaults to AU (big-endian PCM), but
	// transcribers consume headerless, little-endian s16 samples.
	for _, device := range []string{"", "webcam"} {
		t.Run("device="+device, func(t *testing.T) {
			r := &recorder{config: Config{SampleRate: 16000, Channels: 1, Format: "s16", Device: device}}
			want := []string{"--raw", "--format", "s16", "--rate", "16000", "--channels", "1", "-"}
			if device != "" {
				want = append(want, "--target", device)
			}
			if got := r.buildPwRecordArgs(); !reflect.DeepEqual(got, want) {
				t.Fatalf("capture must output raw PCM: got %v, want %v", got, want)
			}
		})
	}
}
