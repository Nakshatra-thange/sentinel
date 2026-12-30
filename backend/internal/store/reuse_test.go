package store

import "testing"

func TestReuseScope(t *testing.T) {
	j := Job{ID: "one", Tenant: "a", Version: 1, Code: "I1"}
	j.Speech.Role = "agent"
	j.Speech.Text = "hello"
	k := j
	k.ID = "two"
	k.Generation++
	if j.cacheKey() != k.cacheKey() {
		t.Fatal("receipt in model input")
	}
	for _, edit := range []func(*Job){func(x *Job) { x.Tenant = "b" }, func(x *Job) { x.Speech.Text = "other" }, func(x *Job) { x.Version++ }, func(x *Job) { x.Context = "different" }, func(x *Job) { x.Speech.Role = "customer" }, func(x *Job) { x.Code = "F2" }, func(x *Job) { x.Speech.Lang = "hi" }} {
		k = j
		edit(&k)
		if j.cacheKey() == k.cacheKey() {
			t.Fatal("unsafe reuse")
		}
	}
}

func TestReuseConfig32(t *testing.T) {
	t.Setenv("INFERENCE_MODE", "local_model")
	j := Job{Tenant: "scope", Version: 1, Code: "I1"}
	key := j.cacheKey()
	for _, mode := range []string{"fixture", "gemini", "multiview", "targeted", "reviewed"} {
		t.Setenv("INFERENCE_MODE", mode)
		if key == j.cacheKey() {
			t.Fatal("configuration collision", mode)
		}
	}
}
