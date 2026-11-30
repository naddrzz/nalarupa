package agent

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/naddrzz/nalarupa/core-go/browser"
	"github.com/naddrzz/nalarupa/core-go/engine"
	"github.com/naddrzz/nalarupa/core-go/jsonv"
	"github.com/naddrzz/nalarupa/core-go/model"
	"github.com/naddrzz/nalarupa/core-go/typesafe"
)

// The agent's UI commands (lib.rs `dispatch`). They lock the engine themselves, so they join the dispatcher
// unlocked.
func init() {
	str := func(req jsonv.Value, k string) (string, bool) { return jsonv.Str(jsonv.Get(req, k)) }
	// required is a string argument, or the error Rust gives when it is missing.
	required := func(req jsonv.Value, k, missing string) (string, error) {
		s, ok := str(req, k)
		if !ok {
			return "", errors.New(missing)
		}
		return s, nil
	}
	done := func(err error) (jsonv.Value, error) {
		if err != nil {
			return nil, err
		}
		return true, nil
	}
	// u64Or is serde's `as_u64().unwrap_or(d)`.
	u64Or := func(req jsonv.Value, k string, d uint64) uint64 {
		if n, ok := jsonv.Get(req, k).(jsonv.Number); ok {
			if u, ok := n.Uint64(); ok {
				return u
			}
		}
		return d
	}
	orDefault := func(req jsonv.Value, k, d string) string {
		if s, ok := str(req, k); ok {
			return s
		}
		return d
	}
	engine.HandleUnlocked("agent_send", func(e *engine.Engine, req jsonv.Value) (jsonv.Value, error) {
		contexts, err := parseCanvasContexts(jsonv.Get(req, "contexts"))
		if err != nil {
			return nil, err
		}
		images, err := parseAttachmentImages(jsonv.Get(req, "images"))
		if err != nil {
			return nil, err
		}
		text := jsonv.StrOr(jsonv.Get(req, "text"))
		var refIDs []string
		for _, item := range jsonv.Items(jsonv.Get(req, "browser_refs")) {
			if id := strings.TrimSpace(jsonv.StrOr(item)); id != "" {
				refIDs = append(refIDs, id)
			}
		}
		webCtx, err := formatAttachedBrowserRefs(e, refIDs)
		if err != nil {
			return nil, err
		}
		if webCtx != "" {
			if strings.TrimSpace(text) != "" {
				text = text + "\n\n" + webCtx
			} else {
				text = "Please inspect the attached web reference(s) and help me design accordingly.\n\n" + webCtx
			}
		}
		return done(SendWithAttachments(e, text, contexts, images,
			u64Or(req, "parallel", 1), orDefault(req, "mode", "split"),
			u64Or(req, "designs", 1), orDefault(req, "iterate", "layout")))
	})
	engine.HandleUnlocked("agent_stop", func(e *engine.Engine, _ jsonv.Value) (jsonv.Value, error) {
		Stop(e)
		return true, nil
	})
	engine.HandleUnlocked("agent_reset", func(e *engine.Engine, _ jsonv.Value) (jsonv.Value, error) { return done(Reset(e)) })
	engine.HandleUnlocked("agent_instructions", func(e *engine.Engine, req jsonv.Value) (jsonv.Value, error) {
		b, ok := str(req, "backend")
		switch {
		case !ok:
			return Instructions(Backend(e)), nil
		case b == "api" || b == "claude-code":
			return Instructions(b), nil
		case b == "provider":
			// A provider gets the API backend's instructions.
			return Instructions("api"), nil
		}
		return nil, fmt.Errorf("unknown backend '%s': api, claude-code or provider", b)
	})
	// Claude Code's own account: its state, and its own browser sign-in and sign-out.
	engine.HandleUnlocked("claude_auth_status", func(*engine.Engine, jsonv.Value) (jsonv.Value, error) { return ClaudeStatus(), nil })
	engine.HandleUnlocked("claude_auth_login", func(e *engine.Engine, req jsonv.Value) (jsonv.Value, error) {
		return done(ClaudeLogin(e, jsonv.IsTrue(jsonv.Get(req, "console"))))
	})
	engine.HandleUnlocked("claude_auth_cancel", func(*engine.Engine, jsonv.Value) (jsonv.Value, error) {
		CancelLogin()
		return true, nil
	})
	engine.HandleUnlocked("claude_auth_logout", func(*engine.Engine, jsonv.Value) (jsonv.Value, error) { return ClaudeLogout() })
	engine.HandleUnlocked("agent_permission", func(e *engine.Engine, req jsonv.Value) (jsonv.Value, error) {
		id, err := required(req, "id", "id required")
		if err != nil {
			return nil, err
		}
		answer, err := required(req, "answer", "answer required: allow, deny or auto")
		if err != nil {
			return nil, err
		}
		return done(AnswerPermission(e, id, answer))
	})
	engine.HandleUnlocked("chat_list", func(e *engine.Engine, _ jsonv.Value) (jsonv.Value, error) { return Chats(e), nil })
	engine.HandleUnlocked("chat_load", func(e *engine.Engine, req jsonv.Value) (jsonv.Value, error) {
		id, err := required(req, "id", "id required")
		if err != nil {
			return nil, err
		}
		return LoadChat(e, id)
	})
	engine.HandleUnlocked("chat_delete", func(e *engine.Engine, req jsonv.Value) (jsonv.Value, error) {
		id, err := required(req, "id", "id required")
		if err != nil {
			return nil, err
		}
		return done(DeleteChat(e, id))
	})
	engine.HandleUnlocked("chat_flush", func(e *engine.Engine, _ jsonv.Value) (jsonv.Value, error) { return done(Shutdown(e)) })
	engine.HandleUnlocked("chat_clear", func(e *engine.Engine, _ jsonv.Value) (jsonv.Value, error) {
		cleared, err := ClearChats(e)
		if err != nil {
			return nil, err
		}
		return cleared, nil
	})
	engine.HandleUnlocked("mcp_install", func(e *engine.Engine, req jsonv.Value) (jsonv.Value, error) {
		var port uint16
		e.Locked(func() { port = e.MCPPort })
		text, err := InstallMCP(jsonv.StrOr(jsonv.Get(req, "client")), port)
		if err != nil {
			return nil, err
		}
		return text, nil
	})
	engine.HandleUnlocked("models_fetch", func(e *engine.Engine, req jsonv.Value) (jsonv.Value, error) {
		target := strings.TrimSpace(orDefault(req, "target", "provider"))
		provID := strings.TrimSpace(jsonv.StrOr(jsonv.Get(req, "id")))
		format := strings.TrimSpace(jsonv.StrOr(jsonv.Get(req, "format")))
		baseURL := strings.TrimSpace(jsonv.StrOr(jsonv.Get(req, "base_url")))
		apiKey := strings.TrimSpace(jsonv.StrOr(jsonv.Get(req, "api_key")))
		reqID := strings.TrimSpace(jsonv.StrOr(jsonv.Get(req, "req_id")))
		persist := jsonv.IsTrue(jsonv.Get(req, "persist"))

		normEndpoint := func(u, def string) string {
			u = strings.TrimRight(strings.TrimSpace(u), "/")
			if u == "" {
				return strings.TrimRight(def, "/")
			}
			return u
		}

		var precheckErr error
		var savedBase string
		e.Locked(func() {
			if target == "api" {
				if format == "" {
					format = "anthropic"
				}
				savedBase, _ = e.Setting("anthropic_base_url")
				if baseURL == "" {
					baseURL = savedBase
				}
				if apiKey == "" || apiKey == engine.Mask {
					if normEndpoint(baseURL, "https://api.anthropic.com") != normEndpoint(savedBase, "https://api.anthropic.com") {
						if _, hasSaved := e.APIKey(); hasSaved {
							precheckErr = errors.New("Enter the API key for the edited Base URL before fetching models.")
							return
						}
					} else {
						apiKey, _ = e.APIKey()
					}
				}
				return
			}
			for _, p := range jsonv.Items(jsonv.Get(e.Settings, "providers")) {
				if provID != "" && jsonv.StrIs(jsonv.Get(p, "id"), provID) {
					if format == "" {
						format = jsonv.StrOr(jsonv.Get(p, "format"))
					}
					savedBase = strings.TrimSpace(jsonv.StrOr(jsonv.Get(p, "base_url")))
					if baseURL == "" {
						baseURL = savedBase
					}
					if apiKey == "" || apiKey == engine.Mask {
						savedKey := strings.TrimSpace(jsonv.StrOr(jsonv.Get(p, "api_key")))
						if normEndpoint(baseURL, "") != normEndpoint(savedBase, "") {
							if savedKey != "" {
								precheckErr = errors.New("Base URL changed; enter the API key for this endpoint before fetching models.")
								return
							}
						} else {
							apiKey = savedKey
						}
					}
					break
				}
			}
		})
		if precheckErr != nil {
			return nil, precheckErr
		}
		if target != "api" && baseURL == "" {
			return nil, errors.New("A base URL is required to fetch models.")
		}
		if apiKey == engine.Mask {
			apiKey = ""
		}
		go func() {
			defer func() {
				if r := recover(); r != nil {
					e.Locked(func() {
						e.Emit(engine.Object("type", "models_fetched", "target", target, "id", provID, "req_id", reqID, "ok", false,
							"models", engine.Strings(nil), "error", fmt.Sprintf("internal error (panic): %v", r)))
					})
				}
			}()
			models, err := model.FetchModels(format, baseURL, apiKey)
			e.Locked(func() {
				if err != nil {
					e.Emit(engine.Object("type", "models_fetched", "target", target, "id", provID, "req_id", reqID, "ok", false,
						"models", engine.Strings(nil), "error", err.Error()))
					return
				}
				var saveErr error
				if target == "api" && len(models) > 0 {
					saveErr = e.SetSetting("anthropic_models", engine.Strings(models))
				} else if target == "provider" && persist && provID != "" && len(models) > 0 {
					list := jsonv.Arr(jsonv.Clone(jsonv.Get(e.Settings, "providers")))
					if list != nil {
						for i, p := range list.Items {
							if jsonv.StrIs(jsonv.Get(p, "id"), provID) &&
								normEndpoint(jsonv.StrOr(jsonv.Get(p, "base_url")), "") == normEndpoint(baseURL, "") {
								seen := map[string]bool{}
								var merged []string
								for _, em := range jsonv.Items(jsonv.Get(p, "models")) {
									if s, ok := jsonv.Str(em); ok && strings.TrimSpace(s) != "" && !seen[strings.TrimSpace(s)] {
										s = strings.TrimSpace(s)
										seen[s] = true
										merged = append(merged, s)
									}
								}
								for _, nm := range models {
									nm = strings.TrimSpace(nm)
									if nm != "" && !seen[nm] {
										seen[nm] = true
										merged = append(merged, nm)
									}
								}
								pObj := jsonv.Obj(jsonv.Clone(p))
								if pObj != nil {
									pObj.Set("models", engine.Strings(merged))
									list.Items[i] = pObj
									saveErr = e.SetSetting("providers", list)
								}
								break
							}
						}
					}
				}
				if saveErr != nil {
					e.Emit(engine.Object("type", "models_fetched", "target", target, "id", provID, "req_id", reqID, "ok", false,
						"models", engine.Strings(nil), "error", saveErr.Error()))
					return
				}
				e.Emit(engine.Object("type", "models_fetched", "target", target, "id", provID, "req_id", reqID, "ok", true,
					"models", engine.Strings(models), "error", ""))
			})
		}()
		return true, nil
	})
	engine.HandleUnlocked("skills_list", func(e *engine.Engine, req jsonv.Value) (jsonv.Value, error) {
		var docPath string
		e.Locked(func() {
			if e.Doc != nil {
				docPath = e.Doc.Path
			}
		})
		force := jsonv.IsTrue(jsonv.Get(req, "refresh"))
		skills := DiscoverSkillsRefresh(docPath, force)
		out := jsonv.NewArray()
		out.Items = make([]jsonv.Value, 0, len(skills))
		for _, s := range skills {
			out.Items = append(out.Items, engine.Object(
				"name", s.Name,
				"description", s.Description,
				"path", s.Path,
				"dir", s.Dir,
				"source", s.Source,
			))
		}
		return out, nil
	})
	normTypeSafeEndpoint := func(u string) string {
		u = strings.TrimRight(strings.TrimSpace(u), "/")
		if u == "" {
			u = typesafe.DefaultBaseURL
		}
		return strings.TrimSuffix(u, "/v1")
	}
	engine.HandleUnlocked("typesafe_test", func(e *engine.Engine, req jsonv.Value) (jsonv.Value, error) {
		apiKey := strings.TrimSpace(jsonv.StrOr(jsonv.Get(req, "api_key")))
		baseURL := strings.TrimSpace(jsonv.StrOr(jsonv.Get(req, "base_url")))
		mod := strings.TrimSpace(jsonv.StrOr(jsonv.Get(req, "model")))
		var precheckErr error
		e.Locked(func() {
			savedBase := e.TypeSafeBaseURL()
			if baseURL == "" {
				baseURL = savedBase
			}
			if apiKey == "" || apiKey == engine.Mask {
				if normTypeSafeEndpoint(baseURL) != normTypeSafeEndpoint(savedBase) {
					if _, hasSaved := e.TypeSafeAPIKey(); hasSaved {
						precheckErr = errors.New("Enter the TypeSafe API key for the edited Base URL before testing.")
						return
					}
				} else {
					apiKey, _ = e.TypeSafeAPIKey()
				}
			}
			if mod == "" {
				mod = e.TypeSafeModel()
			}
		})
		if precheckErr != nil {
			return nil, precheckErr
		}
		if apiKey == "" || apiKey == engine.Mask {
			return nil, errors.New("Enter a TypeSafe API key first.")
		}
		go func() {
			defer func() {
				if r := recover(); r != nil {
					e.Locked(func() {
						e.Emit(engine.Object("type", "typesafe_test", "ok", false, "model", mod, "error", fmt.Sprintf("internal error (panic): %v", r)))
					})
				}
			}()
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			modelUsed, err := typesafe.NewClient(apiKey, baseURL, mod).TestConnection(ctx)
			e.Locked(func() {
				if err != nil {
					e.Emit(engine.Object("type", "typesafe_test", "ok", false, "model", mod, "error", err.Error()))
					return
				}
				e.Emit(engine.Object("type", "typesafe_test", "ok", true, "model", modelUsed, "error", ""))
			})
		}()
		return true, nil
	})
	engine.HandleUnlocked("typesafe_models", func(e *engine.Engine, req jsonv.Value) (jsonv.Value, error) {
		apiKey := strings.TrimSpace(jsonv.StrOr(jsonv.Get(req, "api_key")))
		baseURL := strings.TrimSpace(jsonv.StrOr(jsonv.Get(req, "base_url")))
		var precheckErr error
		e.Locked(func() {
			savedBase := e.TypeSafeBaseURL()
			if baseURL == "" {
				baseURL = savedBase
			}
			if apiKey == "" || apiKey == engine.Mask {
				if normTypeSafeEndpoint(baseURL) != normTypeSafeEndpoint(savedBase) {
					if _, hasSaved := e.TypeSafeAPIKey(); hasSaved {
						precheckErr = errors.New("Enter the TypeSafe API key for the edited Base URL before fetching models.")
						return
					}
				} else {
					apiKey, _ = e.TypeSafeAPIKey()
				}
			}
		})
		if precheckErr != nil {
			return nil, precheckErr
		}
		if apiKey == "" || apiKey == engine.Mask {
			return nil, errors.New("Enter a TypeSafe API key first.")
		}
		go func() {
			defer func() {
				if r := recover(); r != nil {
					e.Locked(func() {
						e.Emit(engine.Object("type", "typesafe_models", "ok", false, "models", engine.Strings(nil), "error", fmt.Sprintf("internal error (panic): %v", r)))
					})
				}
			}()
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			models, err := typesafe.NewClient(apiKey, baseURL, "").ListModels(ctx)
			e.Locked(func() {
				if err != nil {
					e.Emit(engine.Object("type", "typesafe_models", "ok", false, "models", engine.Strings(nil), "error", err.Error()))
					return
				}
				if len(models) > 0 {
					_ = e.SetSetting("typesafe_models_list", engine.Strings(models))
				}
				e.Emit(engine.Object("type", "typesafe_models", "ok", true, "models", engine.Strings(models), "error", ""))
			})
		}()
		return true, nil
	})
	engine.HandleUnlocked("browser_status", func(e *engine.Engine, _ jsonv.Value) (jsonv.Value, error) {
		st := browserManager(e).Status()
		raw, err := json.Marshal(st)
		if err != nil {
			return nil, err
		}
		return jsonv.Parse(raw)
	})
	engine.HandleUnlocked("browser_close", func(e *engine.Engine, _ jsonv.Value) (jsonv.Value, error) {
		CloseBrowser(e)
		emitBrowserStatus(e, browser.SessionStatus{Open: false, Mode: "off"})
		return true, nil
	})
	engine.HandleUnlocked("browser_open", func(e *engine.Engine, req jsonv.Value) (jsonv.Value, error) {
		out := toolBrowserOpen(e, req)
		if out.Error {
			return nil, errors.New(out.Text)
		}
		return jsonv.Parse([]byte(out.Text))
	})
	engine.HandleUnlocked("browser_annotate", func(e *engine.Engine, req jsonv.Value) (jsonv.Value, error) {
		out := toolBrowserAnnotate(e, req)
		if out.Error {
			return nil, errors.New(out.Text)
		}
		return jsonv.Parse([]byte(out.Text))
	})
	engine.HandleUnlocked("browser_fetch", func(e *engine.Engine, req jsonv.Value) (jsonv.Value, error) {
		out := toolFetchWebpage(e, req)
		if out.Error {
			return nil, errors.New(out.Text)
		}
		return engine.Object("overview", out.Text), nil
	})
}

func parseCanvasContexts(raw jsonv.Value) ([]engine.CanvasContextRef, error) {
	if raw == nil {
		return nil, nil
	}
	arr, ok := raw.(*jsonv.Array)
	if !ok {
		return nil, errors.New("contexts must be an array")
	}
	if arr == nil || len(arr.Items) == 0 {
		return nil, nil
	}
	items := arr.Items
	seen := map[string]bool{}
	out := make([]engine.CanvasContextRef, 0, len(items))
	for _, it := range items {
		kind := strings.ToLower(strings.TrimSpace(jsonv.StrOr(jsonv.Get(it, "kind"))))
		id := strings.TrimSpace(jsonv.StrOr(jsonv.Get(it, "id")))
		if kind == "" && id != "" {
			kind = "node"
		}
		switch kind {
		case "node":
			if id == "" {
				continue
			}
			key := "node:" + id
			if seen[key] {
				continue
			}
			seen[key] = true
			w, _ := jsonv.F64(jsonv.Get(it, "w"))
			h, _ := jsonv.F64(jsonv.Get(it, "h"))
			out = append(out, engine.CanvasContextRef{
				Kind:     "node",
				ID:       id,
				Name:     strings.TrimSpace(jsonv.StrOr(jsonv.Get(it, "name"))),
				NodeType: strings.TrimSpace(jsonv.StrOr(jsonv.Get(it, "nodeType"))),
				W:        w,
				H:        h,
			})
		case "viewport":
			if seen["viewport"] {
				continue
			}
			seen["viewport"] = true
			w, _ := jsonv.F64(jsonv.Get(it, "w"))
			h, _ := jsonv.F64(jsonv.Get(it, "h"))
			var vp *[4]float64
			if arr := jsonv.Items(jsonv.Get(it, "viewport")); len(arr) >= 4 {
				var vals [4]float64
				okAll := true
				for i := range 4 {
					f, ok := jsonv.F64(arr[i])
					if !ok {
						okAll = false
						break
					}
					vals[i] = f
				}
				if okAll && vals[2] > 0 && vals[3] > 0 {
					vp = &vals
				}
			}
			name := strings.TrimSpace(jsonv.StrOr(jsonv.Get(it, "name")))
			if name == "" {
				name = "Canvas viewport"
			}
			out = append(out, engine.CanvasContextRef{
				Kind:     "viewport",
				Name:     name,
				NodeType: "viewport",
				W:        w,
				H:        h,
				Viewport: vp,
			})
		}
	}
	return out, nil
}

func sniffImageBytesMediaType(raw []byte) (string, bool) {
	if len(raw) >= 8 && bytes.Equal(raw[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}) {
		return "image/png", true
	}
	if len(raw) >= 3 && raw[0] == 0xff && raw[1] == 0xd8 && raw[2] == 0xff {
		return "image/jpeg", true
	}
	if len(raw) >= 6 && (string(raw[:6]) == "GIF87a" || string(raw[:6]) == "GIF89a") {
		return "image/gif", true
	}
	if len(raw) >= 12 && string(raw[:4]) == "RIFF" && string(raw[8:12]) == "WEBP" {
		return "image/webp", true
	}
	return "", false
}

func sniffImageMediaType(b64 string) string {
	sample := b64
	if len(sample) > 16 {
		sample = sample[:16]
	}
	if raw, err := base64.StdEncoding.DecodeString(sample); err == nil {
		if mt, ok := sniffImageBytesMediaType(raw); ok {
			return mt
		}
	}
	return "image/png"
}

func normalizeExplicitImageMediaType(mt string) (string, bool) {
	mt = strings.ToLower(strings.TrimSpace(mt))
	if mt == "image/jpg" {
		mt = "image/jpeg"
	}
	switch mt {
	case "image/png", "image/jpeg", "image/webp", "image/gif":
		return mt, true
	default:
		return "", false
	}
}

func parseAttachmentImages(raw jsonv.Value) ([]engine.AttachmentImage, error) {
	if raw == nil {
		return nil, nil
	}
	arr, ok := raw.(*jsonv.Array)
	if !ok {
		return nil, errors.New("images must be an array")
	}
	if arr == nil || len(arr.Items) == 0 {
		return nil, nil
	}
	items := arr.Items
	if len(items) > MaxAttachedImages {
		return nil, fmt.Errorf("At most %d images can be attached per message.", MaxAttachedImages)
	}
	out := make([]engine.AttachmentImage, 0, len(items))
	for i, it := range items {
		var name, mt, data string
		var w, h int
		if s, ok := jsonv.Str(it); ok {
			data = strings.TrimSpace(s)
		} else {
			name = strings.TrimSpace(jsonv.StrOr(jsonv.Get(it, "name")))
			mt = strings.TrimSpace(jsonv.StrOr(jsonv.Get(it, "mediaType")))
			if mt == "" {
				mt = strings.TrimSpace(jsonv.StrOr(jsonv.Get(it, "media_type")))
			}
			data = strings.TrimSpace(jsonv.StrOr(jsonv.Get(it, "data")))
			if wf, ok := jsonv.F64(jsonv.Get(it, "width")); ok {
				w = int(wf)
			}
			if hf, ok := jsonv.F64(jsonv.Get(it, "height")); ok {
				h = int(hf)
			}
		}
		var dataURLMT string
		if strings.HasPrefix(data, "data:") {
			if semi := strings.Index(data, ";base64,"); semi > 5 {
				dataURLMT = strings.TrimSpace(data[5:semi])
				data = strings.TrimSpace(data[semi+len(";base64,"):])
			}
		}
		if data == "" {
			return nil, fmt.Errorf("Attached image #%d is empty.", i+1)
		}
		rawBytes, err := base64.StdEncoding.DecodeString(data)
		if err != nil {
			return nil, fmt.Errorf("Attached image #%d is not valid base64.", i+1)
		}
		detectedMT, ok := sniffImageBytesMediaType(rawBytes)
		if !ok {
			return nil, fmt.Errorf("Attached image #%d is not a supported image format (use PNG, JPEG, WebP, or GIF).", i+1)
		}
		if mt != "" {
			normMT, ok := normalizeExplicitImageMediaType(mt)
			if !ok {
				return nil, fmt.Errorf("Attached image #%d has unsupported media type %q (use PNG, JPEG, WebP, or GIF).", i+1, mt)
			}
			if normMT != detectedMT {
				return nil, fmt.Errorf("Attached image #%d media type %q does not match detected image format %q.", i+1, normMT, detectedMT)
			}
		}
		if dataURLMT != "" {
			normURLMT, ok := normalizeExplicitImageMediaType(dataURLMT)
			if !ok {
				return nil, fmt.Errorf("Attached image #%d has unsupported media type %q (use PNG, JPEG, WebP, or GIF).", i+1, dataURLMT)
			}
			if normURLMT != detectedMT {
				return nil, fmt.Errorf("Attached image #%d media type %q does not match detected image format %q.", i+1, normURLMT, detectedMT)
			}
		}
		if name == "" {
			name = fmt.Sprintf("image-%d", i+1)
		}
		out = append(out, engine.AttachmentImage{
			Name:      name,
			MediaType: detectedMT,
			Data:      data,
			Width:     w,
			Height:    h,
		})
	}
	return out, nil
}
