package controllers

import (
	"strconv"

	"transaction_service/internal/observability"

	beego "github.com/beego/beego/v2/server/web"
	"github.com/msys/go-common/trace"
)

// serveLegacy preserves the exact legacy object/scalar and Beego serialization
// by default. Request-ID enrichment is explicit, object-only and collision-safe.
func serveLegacy(c *beego.Controller, encoding ...bool) error {
	enabled, _ := strconv.ParseBool(observability.Config("INCLUDE_REQUEST_ID_IN_LEGACY_BODY", "include_request_id_in_legacy_body", "false"))
	original := c.Data["json"]
	c.Data["json"] = observability.LegacyBody(original, trace.From(c.Ctx.Request.Context()).RequestID, enabled)
	defer func() { c.Data["json"] = original }()
	return c.ServeJSON(encoding...)
}

// respondError is reserved for new error paths; legacy responses use serveLegacy.
func respondError(c *beego.Controller, status int, code, message string) {
	observability.RespondError(c.Ctx, status, code, message)
}
