package httpplatform

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

// HeaderContextPatientID identifies the patient bound to the active browser tab (TDD.md §3.1).
const HeaderContextPatientID = "X-Context-Patient-Id"

// PatientContextGuard blocks cross-tab patient mutations with HTTP 409 Conflict when header != route patient_id.
func PatientContextGuard() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !isMutatingMethod(r.Method) {
				next.ServeHTTP(w, r)
				return
			}

			routePatientID := strings.TrimSpace(chi.URLParam(r, "patient_id"))
			if routePatientID == "" {
				next.ServeHTTP(w, r)
				return
			}

			headerPatientID := strings.TrimSpace(r.Header.Get(HeaderContextPatientID))
			if headerPatientID == "" || !strings.EqualFold(headerPatientID, routePatientID) {
				WriteProblem(
					w,
					r,
					http.StatusConflict,
					"Patient Context Mismatch",
					"Konteks pasien pada tab aktif tidak sesuai dengan pasien tujuan mutasi. Muat ulang konteks tab sebelum melanjutkan.",
					"https://simrs.sidawangi.local/errors/context-mismatch",
					Violation{
						Field:   HeaderContextPatientID,
						Code:    "CONTEXT_MISMATCH",
						Message: "Header konteks pasien tidak cocok dengan parameter rute pasien.",
					},
				)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func isMutatingMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}
