package routes

import (
	"net/http"

	"github.com/todorpopov/go_api_template/internal/server/handlers"
	"github.com/todorpopov/go_api_template/internal/server/middleware"
	"github.com/todorpopov/go_api_template/internal/server/writer"
	"go.uber.org/zap"
)

func RegisterGeneralRoutes(s *http.ServeMux, writer *writer.HttpWriter, logger *zap.Logger) {
	logger.Info("Registering general routes")

	s.Handle("GET /",
		middleware.Chain(
			handlers.PingHandler(writer),
			middleware.Logging(logger),
		),
	)
}
