
# config

```go
import git.tntdev.local/trinitrotoluen/marsi-group/messerver/pkg/config
```

## Index

- [type AppConfig](#type-appconfig)
  - [NewConfig() (AppConfig, error)](#func-newconfig-appconfig-error)
  - [CheckVersion(string)](#func-appconfig-checkversionstring)
  - [FromYAMLFile(string) (AppConfig, error)](#func-appconfig-fromyamlfilestring-appconfig-error)
- [type ConfigAllowDenyList](#type-configallowdenylist)
  - [AddrAllowed(string) bool](#func-configallowdenylist-addrallowedstring-bool)
- [type ConfigAuth](#type-configauth)
- [type ConfigAuthAPIKey](#type-configauthapikey)
- [type ConfigAuthAPIToken](#type-configauthapitoken)
- [type ConfigAuthBasic](#type-configauthbasic)
- [type ConfigAuthBasicUserPass](#type-configauthbasicuserpass)
- [type ConfigCLI](#type-configcli)
  - [IsCLI() bool](#func-configcli-iscli-bool)
  - [Run() error](#func-configcli-run-error)
- [type ConfigDatabase](#type-configdatabase)
- [type ConfigIncludeMachine](#type-configincludemachine)
- [type ConfigLocationPath](#type-configlocationpath)
  - [PathMatches(string) (bool, error)](#func-configlocationpath-pathmatchesstring-bool-error)
  - [Setup() error](#func-configlocationpath-setup-error)
- [type ConfigLog](#type-configlog)
  - [StdoutOutput() bool](#func-configlog-stdoutoutput-bool)
- [type ConfigMachine](#type-configmachine)
  - [NewMachineFromFile(string) (ConfigMachine, error)](#func-newmachinefromfilestring-configmachine-error)
  - [Mkdir(string) error](#func-configmachine-mkdirstring-error)
- [type ConfigMetrics](#type-configmetrics)
  - [Enabled() bool](#func-configmetrics-enabled-bool)
  - [EnabledFor() bool](#func-configmetrics-enabledfor-bool)
- [type ConfigNodeID](#type-confignodeid)
  - [GetName() string](#func-confignodeid-getname-string)
  - [GetNodeID() string](#func-confignodeid-getnodeid-string)
  - [SetName(string)](#func-confignodeid-setnamestring)
- [type ConfigOPC](#type-configopc)
- [type ConfigOPCClient](#type-configopcclient)
- [type ConfigReport](#type-configreport)
- [type ConfigServer](#type-configserver)
- [type ConfigServerHTTP](#type-configserverhttp)
- [type ConfigServerHTTPS](#type-configserverhttps)
  - [IsSet() error](#func-configserverhttps-isset-error)
- [type ConfigServerUNIX](#type-configserverunix)
  - [AdminEnabled() bool](#func-configserverunix-adminenabled-bool)
  - [IsSet() error](#func-configserverunix-isset-error)
- [type ConfigTLS](#type-configtls)
- [type Roles](#type-roles)


## type [AppConfig](<config.go#L18>)
```go
type AppConfig struct {
	Config		string	`yaml:"-"`
	ConfigCreate	string	`yaml:"-"`
	Version		bool	`yaml:"-"`

	DataDir		string			`yaml:"data_dir"`
	AssetsDir	string			`yaml:"assets_dir"`
	TemplatesDir	string			`yaml:"templates_dir"`
	Database	ConfigDatabase		`yaml:"database"`
	CLI		ConfigCLI		`yaml:"-"`
	Server		ConfigServer		`yaml:"server"`
	Log		ConfigLog		`yaml:"log"`
	Auth		*ConfigAuth		`yaml:"auth"`
	Report		*ConfigReport		`yaml:"report"`
	IncludeMachines	[]ConfigIncludeMachine	`yaml:"include_machines"`
	Machines	[]*ConfigMachine	`yaml:"machines"`
	Metrics		*ConfigMetrics		`yaml:"metrics"`
	// contains filtered or unexported fields
}
```

## func [NewConfig() (AppConfig, error)](<config.go#L37>)

```go
func NewConfig() (*AppConfig, error)
```

## func (*AppConfig) [CheckVersion(string)](<config.go#L64>)

```go
func (c *AppConfig) CheckVersion(version string)
```
## func (AppConfig) [FromYAMLFile(string) (AppConfig, error)](<config.go#L71>)

```go
func (c AppConfig) FromYAMLFile(path string) (cfg *AppConfig, err error)
```

## type [ConfigAllowDenyList](<auth.go#L8>)
```go
type ConfigAllowDenyList struct {
	AllowFrom	[]string	`yaml:"allow_from"`
	DenyFrom	[]string	`yaml:"deny_from"`
	DenyAll		bool		`yaml:"deny_all"`
}
```

## func (*ConfigAllowDenyList) [AddrAllowed(string) bool](<auth.go#L14>)

```go
func (c *ConfigAllowDenyList) AddrAllowed(addr string) bool
```

## type [ConfigAuth](<auth.go#L36>)
```go
type ConfigAuth struct {
	Basic	*ConfigAuthBasic	`yaml:"basic"`
	APIKey	*ConfigAuthAPIKey	`yaml:"api_key"`
}
```

## type [ConfigAuthAPIKey](<auth.go#L53>)
```go
type ConfigAuthAPIKey struct {
	Tokens []ConfigAuthAPIToken `yaml:"tokens"`
}
```

## type [ConfigAuthAPIToken](<auth.go#L57>)
```go
type ConfigAuthAPIToken struct {
	Token	string	`yaml:"token"`
	Roles	Roles	`yaml:"roles"`
}
```

## type [ConfigAuthBasic](<auth.go#L43>)
```go
type ConfigAuthBasic struct {
	Users []ConfigAuthBasicUserPass `yaml:"users"`
}
```

## type [ConfigAuthBasicUserPass](<auth.go#L47>)
```go
type ConfigAuthBasicUserPass struct {
	Username	string	`yaml:"username"`
	Password	string	`yaml:"password"`
	Roles		Roles	`yaml:"roles"`
}
```

## type [ConfigCLI](<config.go#L192>)
```go
type ConfigCLI struct {
	Config	bool
	Reload	bool
}
```

## func (*ConfigCLI) [IsCLI() bool](<config.go#L203>)

```go
func (c *ConfigCLI) IsCLI() bool
```
## func (*ConfigCLI) [Run() error](<config.go#L211>)

```go
func (c *ConfigCLI) Run() error
```

## type [ConfigDatabase](<database.go#L9>)
```go
type ConfigDatabase struct {
	Path string `yaml:"path"`
}
```

## type [ConfigIncludeMachine](<machine.go#L14>)
```go
type ConfigIncludeMachine struct {
	Path string `yaml:"path"`
}
```

## type [ConfigLocationPath](<auth.go#L62>)
```go
type ConfigLocationPath struct {
	Path	string	`yaml:"path"`

	AllowList	*ConfigAllowDenyList	`yaml:"allow_list"`
	// contains filtered or unexported fields
}
```

## func (*ConfigLocationPath) [PathMatches(string) (bool, error)](<auth.go#L86>)

```go
func (c *ConfigLocationPath) PathMatches(path string) (bool, error)
```
## func (*ConfigLocationPath) [Setup() error](<auth.go#L68>)

```go
func (c *ConfigLocationPath) Setup() (err error)
```

## type [ConfigLog](<log.go#L5>)
```go
type ConfigLog struct {
	Output	string	`yaml:"output"`

	Format			string	`yaml:"format"`
	Level			string	`yaml:"level"`
	LogSQL			bool	`yaml:"log_sql"`
	LogSQLTraceQueries	bool	`yaml:"log_sql_trace_queries"`
	LogSQLTraceErrors	bool	`yaml:"log_sql_trace_errors"`
	LogSQLTraceSlowQueries	bool	`yaml:"log_sql_trace_slow_queries"`
	// contains filtered or unexported fields
}
```

## func (*ConfigLog) [StdoutOutput() bool](<log.go#L69>)

```go
func (c *ConfigLog) StdoutOutput() bool
```

## type [ConfigMachine](<machine.go#L25>)
```go
type ConfigMachine struct {
	ID		uint			`yaml:"-"`
	AllowList	*ConfigAllowDenyList	`yaml:"allow_list"`
	Name		string			`yaml:"name"`
	Default		bool			`yaml:"default"`
	Tag		string			`yaml:"tag"`
	Auth		*ConfigAuth		`yaml:"auth"`
	Report		*ConfigReport		`yaml:"report"`
	OPC		*ConfigOPC		`yaml:"opc"`
	Pallete		string			`yaml:"pallete"`
	WorkOrder	string			`yaml:"work_order"`
	Box		string			`yaml:"box"`
}
```

## func [NewMachineFromFile(string) (ConfigMachine, error)](<machine.go#L39>)

```go
func NewMachineFromFile(path string) (cfg *ConfigMachine, err error)
```

## func (*ConfigMachine) [Mkdir(string) error](<machine.go#L48>)

```go
func (c *ConfigMachine) Mkdir(dataDir string) error
```

## type [ConfigMetrics](<metrics.go#L5>)
```go
type ConfigMetrics struct {
	Path		string		`yaml:"path"`
	ServiceName	string		`yaml:"service_name"`
	EnableOn	enableMetrics	`yaml:"enable_on"`
	Auth		*ConfigAuth	`yaml:"auth"`
}
```

## func (*ConfigMetrics) [Enabled() bool](<metrics.go#L31>)

```go
func (c *ConfigMetrics) Enabled(r *http.Request) bool
```
## func (*ConfigMetrics) [EnabledFor() bool](<metrics.go#L25>)

```go
func (c *ConfigMetrics) EnabledFor(r *http.Request) bool
```

## type [ConfigNodeID](<opc.go#L35>)
```go
type ConfigNodeID struct {
	DBID		uint		`yaml:"-"`
	MachineId	uint		`yaml:"-"`
	Namespace	int		`yaml:"namespace"`
	ID		string		`yaml:"id"`
	Tolerance	configTolerance	`yaml:"tolerance"`
	Name		string		`yaml:"name"`
	Exponent	int		`yaml:"exponent"`
	LastValue	string		`yaml:"-"`
	Index		int		`yaml:"-"`
}
```

## func (*ConfigNodeID) [GetName() string](<opc.go#L54>)

```go
func (c *ConfigNodeID) GetName() string
```
## func (*ConfigNodeID) [GetNodeID() string](<opc.go#L47>)

```go
func (c *ConfigNodeID) GetNodeID() string
```
## func (*ConfigNodeID) [SetName(string)](<opc.go#L58>)

```go
func (c *ConfigNodeID) SetName(name string)
```

## type [ConfigOPC](<opc.go#L8>)
```go
type ConfigOPC struct {
	MachineID		uint			`yaml:"-"`
	Server			*configOPCServer	`yaml:"server"`
	Client			*ConfigOPCClient	`yaml:"client"`
	Name			string			`yaml:"name"`
	Nodes			[]ConfigNodeID		`yaml:"nodes"`
	NodeIDMeasurementEnd	*ConfigNodeID		`yaml:"node_id_measurement_end"`
}
```

## type [ConfigOPCClient](<opc.go#L28>)
```go
type ConfigOPCClient struct {
	Location	string		`yaml:"location"`
	Port		string		`yaml:"port"`
	Auth		*configOPCAuth	`yaml:"auth"`
	Interval	time.Duration	`yaml:"interval"`
}
```

## type [ConfigReport](<report.go#L3>)
```go
type ConfigReport struct {
	Title			string	`yaml:"title"`
	LogoPath		string	`yaml:"logo_image"`
	IncludeTimestamp	bool	`yaml:"include_timestamp"`
	IncludeRequestData	bool	`yaml:"include_request_data"`
	Copyright		string	`yaml:"copyright"`
	BottomText		string	`yaml:"bottom_text"`
	Description		string	`yaml:"description"`
}
```

## type [ConfigServer](<server.go#L15>)
```go
type ConfigServer struct {
	HTTP	ConfigServerHTTP	`yaml:"http"`
	HTTPS	ConfigServerHTTPS	`yaml:"https"`
	UNIX	ConfigServerUNIX	`yaml:"unix"`
}
```

## type [ConfigServerHTTP](<server.go#L21>)
```go
type ConfigServerHTTP struct {
	IP	string	`yaml:"ip"`
	Port	string	`yaml:"port"`
}
```

## type [ConfigServerHTTPS](<server.go#L26>)
```go
type ConfigServerHTTPS struct {
	IP	string		`yaml:"ip"`
	Port	string		`yaml:"port"`
	TLS	ConfigTLS	`yaml:"tls"`
}
```

## func (*ConfigServerHTTPS) [IsSet() error](<server.go#L32>)

```go
func (c *ConfigServerHTTPS) IsSet() error
```

## type [ConfigServerUNIX](<server.go#L51>)
```go
type ConfigServerUNIX struct {
	Path		string	`yaml:"path"`
	EnableAdmin	*bool	`yaml:"enable_admin"`
}
```

## func (*ConfigServerUNIX) [AdminEnabled() bool](<server.go#L56>)

```go
func (c *ConfigServerUNIX) AdminEnabled() bool
```
## func (*ConfigServerUNIX) [IsSet() error](<server.go#L63>)

```go
func (c *ConfigServerUNIX) IsSet() error
```

## type [ConfigTLS](<config.go#L249>)
```go
type ConfigTLS struct {
	UseTLS		bool	`yaml:"use_tls"`
	Certificate	string	`yaml:"certificate"`
	CACertificate	string	`yaml:"ca_certificate"`
	PrivateKey	string	`yaml:"private_key"`
}
```

## type [Roles](<auth.go#L41>)
```go
type Roles []string
```

