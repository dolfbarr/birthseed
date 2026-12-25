package server

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

// rpcError sanitizes any Go error into a localized, player-safe wire.RPCError (UP-71),
// logging the raw technical error strictly to os.Stderr.
func (s *Server) rpcError(code int, err error) *wire.RPCError {
	lang := "en"
	if s != nil && s.prefs.Lang != "" {
		lang = s.prefs.Lang
	}
	return s.rpcErrorLang(code, err, lang)
}

func (s *Server) rpcErrorLang(code int, err error, lang string) *wire.RPCError {
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "[birthseed:rpc:%d] %v\n", code, err)
	}
	ru := strings.EqualFold(strings.TrimSpace(lang), "ru")
	if s != nil && s.engine != nil && err != nil {
		var blk *sim.ActionBlockedError
		if errors.As(err, &blk) || errors.Is(err, sim.ErrInvalidCommand) {
			if msg := s.engine.FormatCommandError(lang, err); msg != "" && !strings.HasPrefix(msg, "[missing:") {
				return &wire.RPCError{Code: code, Message: msg}
			}
		}
	}

	key := "modern.err.server.internal"
	fallbackEN := "An unexpected internal error occurred."
	fallbackRU := "Произошла внутренняя ошибка сервера."
	switch code {
	case wire.CodeParseError, wire.CodeInvalidParams, wire.CodeInvalidInput:
		key = "modern.err.server.invalid_params"
		fallbackEN = "Invalid request parameters."
		fallbackRU = "Некорректные параметры запроса."
	case wire.CodePersistenceFailed:
		key = "modern.err.server.persistence_failed"
		fallbackEN = "Could not save or load timeline data."
		fallbackRU = "Не удалось сохранить или загрузить данные линии времени."
	case wire.CodeSimBlocked, wire.CodeConflict, wire.CodeIronmanForbidden:
		key = "modern.err.unavailable"
		fallbackEN = "Action currently unavailable."
		fallbackRU = "Действие сейчас недоступно."
	}

	if s != nil && s.engine != nil {
		if rendered := s.engine.RenderTextRef(lang, kernel.NewTextRef(key, nil)); rendered != "" && !strings.HasPrefix(rendered, "[missing:") {
			return &wire.RPCError{Code: code, Message: rendered}
		}
	}
	if ru {
		return &wire.RPCError{Code: code, Message: fallbackRU}
	}
	return &wire.RPCError{Code: code, Message: fallbackEN}
}
