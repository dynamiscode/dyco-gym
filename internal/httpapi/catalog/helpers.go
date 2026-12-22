package catalog

import httpapi "github.com/dynamiscode/dyco-gym/internal/httpapi"

func parseETag(value string) (int64, bool) { return httpapi.ParseETag(value) }
