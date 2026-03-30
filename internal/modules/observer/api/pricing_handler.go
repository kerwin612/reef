package api

import (
	"encoding/json"
	"net/http"

	"github.com/kerwin612/reef/internal/modules/observer/pricing"
)

func (rt *Router) handleGetPricingConfig(w http.ResponseWriter, _ *http.Request) {
	if rt.store.PricingDB == nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"builtin": map[string]pricing.ModelPricing{},
			"custom":  map[string]pricing.ModelPricing{},
			"merged":  map[string]pricing.ModelPricing{},
		})
		return
	}

	db := rt.store.PricingDB()
	if db == nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"builtin": map[string]pricing.ModelPricing{},
			"custom":  map[string]pricing.ModelPricing{},
			"merged":  map[string]pricing.ModelPricing{},
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"builtin": db.GetBuiltin(),
		"custom":  db.GetCustom(),
		"merged":  db.GetAll(),
	})
}

func (rt *Router) handleGetPricing(w http.ResponseWriter, _ *http.Request) {
	if rt.store.PricingDB == nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"models": map[string]pricing.ModelPricing{},
		})
		return
	}

	db := rt.store.PricingDB()
	if db == nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"models": map[string]pricing.ModelPricing{},
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"models": db.GetAll(),
	})
}

func (rt *Router) handleSetModelPrice(w http.ResponseWriter, r *http.Request) {
	if rt.store.PricingDB == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "pricing not configured"})
		return
	}

	name := r.PathValue("name")
	if name == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing model name"})
		return
	}

	var p pricing.ModelPricing
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}

	db := rt.store.PricingDB()
	if db == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "pricing not available"})
		return
	}

	if err := db.Set(name, p); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (rt *Router) handleDeleteModelPrice(w http.ResponseWriter, r *http.Request) {
	if rt.store.PricingDB == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "pricing not configured"})
		return
	}

	name := r.PathValue("name")
	if name == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing model name"})
		return
	}

	db := rt.store.PricingDB()
	if db == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "pricing not available"})
		return
	}

	if err := db.Remove(name); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (rt *Router) handleResetPricing(w http.ResponseWriter, _ *http.Request) {
	if rt.store.PricingDB == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "pricing not configured"})
		return
	}

	db := rt.store.PricingDB()
	if db == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "pricing not available"})
		return
	}

	if err := db.ResetCustoms(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
