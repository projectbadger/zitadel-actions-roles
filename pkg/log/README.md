
# log

```go
import github.com/projectbadger/zitadel-actions-roles/pkg/log
```

## Index

- [Setup(ConfigLog) error](#func-setupconfiglog-error)

- [type SlogLogger](#type-sloglogger)
  - [NewSlogLogger() SlogLogger](#func-newsloglogger-sloglogger)
  - [Error(Context, string)](#func-sloglogger-errorcontext-string)
  - [Info(Context, string)](#func-sloglogger-infocontext-string)
  - [LogMode(LogLevel) gormlogger](#func-sloglogger-logmodeloglevel-gormlogger)
  - [Trace(Context, Time, error, error)](#func-sloglogger-tracecontext-time-error-error)
  - [Warn(Context, string)](#func-sloglogger-warncontext-string)

## func [Setup(ConfigLog) error](<log.go#L30>)

```go
func Setup(cfg config.ConfigLog) error
```


## type [SlogLogger](<log.go#L68>)
```go
type SlogLogger struct {
	// contains filtered or unexported fields
}
```

## func [NewSlogLogger() SlogLogger](<log.go#L79>)

```go
func NewSlogLogger(cfg *config.ConfigLog) *SlogLogger
```

## func (*SlogLogger) [Error(Context, string)](<log.go#L108>)

```go
func (l *SlogLogger) Error(ctx context.Context, msg string, args ...interface{})
```
## func (*SlogLogger) [Info(Context, string)](<log.go#L100>)

```go
func (l *SlogLogger) Info(ctx context.Context, msg string, args ...interface{})
```
## func (*SlogLogger) [LogMode(LogLevel) gormlogger](<log.go#L155>)

```go
func (l *SlogLogger) LogMode(level gormlogger.LogLevel) gormlogger.Interface
```
## func (*SlogLogger) [Trace(Context, Time, error, error)](<log.go#L112>)

```go
func (l *SlogLogger) Trace(ctx context.Context, begin time.Time, fc func() (sql string, rowsAffected int64), err error)
```
## func (*SlogLogger) [Warn(Context, string)](<log.go#L104>)

```go
func (l *SlogLogger) Warn(ctx context.Context, msg string, args ...interface{})
```

