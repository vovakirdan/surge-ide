package logging

import (
	"os"
	"time"

	"github.com/rs/zerolog"
)

// Logger - интерфейс для структурированного логирования.
// Поддерживает логирование с контекстными полями и разные уровни.
//
// Примеры использования:
//
//	// Простое логирование
//	logger.Info("User logged in")
//
//	// Логирование с полями
//	logger.WithField("user_id", 123).Info("User logged in")
//	logger.WithFields(map[string]interface{}{"user_id": 123, "ip": "192.168.1.1"}).Info("Request received")
//
//	// Логирование с ошибкой
//	if err != nil {
//	    logger.WithError(err).Error("Failed to process request")
//	}
//
//	// Разные уровни
//	logger.Debug("Detailed debug information")
//	logger.Warn("Deprecated API used")
//	logger.Error("Operation failed")
//	logger.Fatal("Critical error, exiting") // завершает процесс
type Logger interface {
	// Debug логирует сообщение уровня debug
	Debug(msg string)
	// Info логирует информационное сообщение
	Info(msg string)
	// Warn логирует предупреждение
	Warn(msg string)
	// Error логирует ошибку
	Error(msg string)
	// Fatal логирует критическую ошибку и завершает процесс
	Fatal(msg string)

	// С методами для добавления контекстных полей
	WithField(key string, value interface{}) Logger
	WithFields(fields map[string]interface{}) Logger
	WithError(err error) Logger
}

// ZeroLogger - реализация Logger на основе zerolog
type ZeroLogger struct {
	logger zerolog.Logger
}

// New создает новый экземпляр ZeroLogger с настройками по умолчанию
func New() Logger {
	// Настройка для красивого вывода в консоль
	output := zerolog.ConsoleWriter{
		Out:        os.Stderr,
		TimeFormat: time.RFC3339,
		NoColor:    false,
	}

	// Создаем логгер с текущим временем
	logger := zerolog.New(output).With().Timestamp().Logger()

	return &ZeroLogger{logger: logger}
}

// Debug логирует debug сообщение
func (z *ZeroLogger) Debug(msg string) {
	z.logger.Debug().Msg(msg)
}

// Info логирует информационное сообщение
func (z *ZeroLogger) Info(msg string) {
	z.logger.Info().Msg(msg)
}

// Warn логирует предупреждение
func (z *ZeroLogger) Warn(msg string) {
	z.logger.Warn().Msg(msg)
}

// Error логирует ошибку
func (z *ZeroLogger) Error(msg string) {
	z.logger.Error().Msg(msg)
}

// Fatal логирует критическую ошибку и завершает процесс
func (z *ZeroLogger) Fatal(msg string) {
	z.logger.Fatal().Msg(msg)
}

// WithField добавляет одно поле к последующим логам
func (z *ZeroLogger) WithField(key string, value interface{}) Logger {
	return &ZeroLogger{logger: z.logger.With().Interface(key, value).Logger()}
}

// WithFields добавляет несколько полей к последующим логам
func (z *ZeroLogger) WithFields(fields map[string]interface{}) Logger {
	ctx := z.logger.With()
	for k, v := range fields {
		ctx = ctx.Interface(k, v)
	}
	return &ZeroLogger{logger: ctx.Logger()}
}

// WithError добавляет ошибку к последующим логам
func (z *ZeroLogger) WithError(err error) Logger {
	return &ZeroLogger{logger: z.logger.With().Err(err).Logger()}
}

// SetGlobalLevel устанавливает глобальный уровень логирования
func SetGlobalLevel(level zerolog.Level) {
	zerolog.SetGlobalLevel(level)
}

// GetGlobalLevel возвращает текущий глобальный уровень логирования
func GetGlobalLevel() zerolog.Level {
	return zerolog.GlobalLevel()
}
