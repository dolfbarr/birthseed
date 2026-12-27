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

// rpcErrorKey builds a localized wire.RPCError directly from a pack locale key (QA-08).
func (s *Server) rpcErrorKey(code int, key string, params map[string]kernel.ParamValue) *wire.RPCError {
	lang := "en"
	if s != nil && s.prefs.Lang != "" {
		lang = s.prefs.Lang
	}
	return s.rpcErrorKeyLang(code, key, lang, params)
}

func (s *Server) rpcErrorKeyLang(code int, key, lang string, params map[string]kernel.ParamValue) *wire.RPCError {
	if s != nil && s.engine != nil && key != "" {
		if rendered := s.engine.RenderTextRef(lang, kernel.NewTextRef(key, params)); rendered != "" && !strings.HasPrefix(rendered, "[missing:") {
			return &wire.RPCError{Code: code, Message: rendered, ErrorKey: key}
		}
	}
	return s.rpcErrorLang(code, nil, lang)
}

func (s *Server) rpcErrorLang(code int, err error, lang string) *wire.RPCError {
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "[birthseed:rpc:%d] %v\n", code, err)
	}
	ru := strings.EqualFold(strings.TrimSpace(lang), "ru")
	if s != nil && s.engine != nil && err != nil {
		var blk *sim.ActionBlockedError
		isBlocked := errors.As(err, &blk)
		if isBlocked || errors.Is(err, sim.ErrInvalidCommand) {
			if msg := s.engine.FormatCommandError(lang, err); msg != "" && !strings.HasPrefix(msg, "[missing:") {
				errKey := ""
				if isBlocked && blk != nil && blk.Code != "" {
					errKey = string(blk.Code)
				}
				return &wire.RPCError{Code: code, Message: msg, ErrorKey: errKey}
			}
		}
	}

	key := "modern.err.server.internal"
	fallbackEN := "An unexpected internal error occurred."
	fallbackRU := "Произошла внутренняя ошибка сервера."
	switch code {
	case wire.CodeParseError:
		key = "modern.err.server.parse_error"
		fallbackEN = "Invalid request format."
		fallbackRU = "Некорректный формат запроса."
	case wire.CodeInvalidRequest:
		key = "modern.err.server.invalid_request"
		fallbackEN = "Malformed RPC request."
		fallbackRU = "Некорректный запрос к серверу."
	case wire.CodeMethodNotFound:
		key = "modern.err.server.method_not_found"
		fallbackEN = "Requested operation is not supported."
		fallbackRU = "Запрошенная операция не поддерживается."
	case wire.CodeInvalidParams, wire.CodeInvalidInput:
		key = "modern.err.server.invalid_params"
		fallbackEN = "Invalid request parameters."
		fallbackRU = "Некорректные параметры запроса."
	case wire.CodeTimelineNotFound:
		key = "modern.err.server.timeline_not_found"
		fallbackEN = "The selected timeline could not be found."
		fallbackRU = "Выбранная линия времени не найдена."
	case wire.CodeSeqMismatch:
		key = "modern.err.server.seq_mismatch"
		fallbackEN = "Timeline state changed before this request ran. Refresh and try again."
		fallbackRU = "Состояние линии времени изменилось до выполнения запроса. Обновите данные и повторите попытку."
	case wire.CodePersistenceFailed:
		key = "modern.err.server.persistence_failed"
		fallbackEN = "Could not save or load timeline data."
		fallbackRU = "Не удалось сохранить или загрузить данные линии времени."
	case wire.CodeIronmanForbidden:
		key = "modern.err.server.ironman_fork_forbidden"
		fallbackEN = "Ironman timelines cannot be forked."
		fallbackRU = "Линию времени в режиме «Железная воля» нельзя разветвить."
	case wire.CodePackHashMismatch:
		key = "modern.err.server.pack_hash_mismatch"
		fallbackEN = "Save or challenge pack version does not match the active simulation packs."
		fallbackRU = "Версия пакетов данных сохранения или испытания не совпадает с активной."
	case wire.CodeInterruptPending:
		key = "modern.err.server.interrupt_pending"
		fallbackEN = "Resolve the pending decision before continuing."
		fallbackRU = "Сначала примите текущее решение, прежде чем продолжать."
	case wire.CodeNotAuthenticated:
		key = "modern.err.server.not_authenticated"
		fallbackEN = "Session authentication is required to access the local simulation server."
		fallbackRU = "Для доступа к локальному серверу симуляции требуется аутентификация сессии."
	case wire.CodeSimBlocked, wire.CodeConflict:
		key = "modern.err.unavailable"
		fallbackEN = "Action currently unavailable."
		fallbackRU = "Действие сейчас недоступно."
	}

	if s != nil && s.engine != nil {
		if rendered := s.engine.RenderTextRef(lang, kernel.NewTextRef(key, nil)); rendered != "" && !strings.HasPrefix(rendered, "[missing:") {
			return &wire.RPCError{Code: code, Message: rendered, ErrorKey: key}
		}
	}
	if ru {
		return &wire.RPCError{Code: code, Message: fallbackRU, ErrorKey: key}
	}
	return &wire.RPCError{Code: code, Message: fallbackEN, ErrorKey: key}
}
