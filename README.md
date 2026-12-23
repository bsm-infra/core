# BSM-SDK Core

企业级 Go 后端开发工具包核心模块，为微服务提供配置管理、加密解密、缓存、数据库、消息队列、中间件、统一响应等基础设施能力。

- **模块路径**：`github.com/bsm-infra/core`
- **Go 版本**：1.27.5+
- **定位**：被其它 Go 服务以库方式引用（`import`），不单独作为进程运行。

> 本文档同时面向人类开发者与 AI 编码助手：每个模块均给出**导入路径、公开 API 签名、用途**，便于检索与自动调用。

---

## 目录

- [1. 安装与环境准备](#1-安装与环境准备)
- [2. 典型微服务骨架](#2-典型微服务骨架)
  - [2.1 目录结构](#21-目录结构)
  - [2.2 配置](#22-配置internalconfigconfiggo)
  - [2.3 基础设施装配](#23-基础设施装配internalimplimplgo)
  - [2.4 Server 注册](#24-server-注册internalservernewgo)
  - [2.5 服务入口](#25-服务入口cmdmainmaingo)
  - [2.6 业务逻辑](#26-业务逻辑internallogic)
  - [2.7 配置样例](#27-配置样例etcmyservice_devyaml)
- [3. 模块与 API 速查](#3-模块与-api-速查)
  - [3.1 utils — 通用工具](#31-utils--通用工具)
  - [3.2 conf / env — 配置与环境](#32-conf--env--配置与环境)
  - [3.3 crypto — 加密解密](#33-crypto--加密解密)
  - [3.4 database — 数据库](#34-database--数据库)
  - [3.5 cache — 缓存](#35-cache--缓存)
  - [3.6 queue — 消息队列](#36-queue--消息队列)
  - [3.7 middleware — HTTP 中间件](#37-middleware--http-中间件)
  - [3.8 infra — 统一响应/日志/健康检查](#38-infra--统一响应日志健康检查)
  - [3.9 service / with — 服务与装配](#39-service--with--服务与装配)
  - [3.10 errcode — 错误码](#310-errcode--错误码)
  - [3.11 logger / printer / vars / types / third / licence](#311-其它模块)
- [4. 错误码一览](#4-错误码一览)
- [5. AI / 工具调用指南](#5-ai--工具调用指南)

---

## 1. 安装与环境准备

引用：

```bash
go get github.com/bsm-infra/core@latest
```

运行时环境变量（由 `env.NewEnv()` 读取，前缀 `BSM_`）：

| 变量 | 说明 | 示例 |
|------|------|------|
| `BSM_Workspace` | 工作区名称，决定回退配置文件 | `def` |
| `BSM_RuntimeMode` | 运行模式，决定配置文件后缀 | `dev` / `prod` |
| `BSM_Prefix` | 配置根目录（其下 `etc/` 存放 YAML） | `/usr/local/bsm` |
| `BSM_JwtSecretKey` | JWT 签名密钥（16/24/32 字节）；非 `dev` 模式必须显式配置 | `your_secret_key_xxx` |

配置加载规则：`conf.New(srvKey, &cfg)` 会读取 `${BSM_Prefix}/etc/{srvKey小写}_{mode}.yaml`；文件不存在时回退到 `workspace_{workspace}_{mode}.yaml`。配置文件中的 `$VAR` / `${VAR}` 仅在其已在环境中定义时替换，未定义的原样保留（避免 bcrypt 哈希等含 `$` 的值被误替换）。

---

## 2. 典型微服务骨架

以下骨架参考真实服务 `bsm-infra/full/module/base/passport`，展示一个基于 **gRPC + grpc-gateway + etcd 注册** 的微服务如何组装 core SDK。（纯 HTTP 服务可改用 `middleware.JwtAuth` / `Cors` / `infra.Response`，见 §3.7–3.8。）

### 2.1 目录结构

```
myservice/
├── cmd/main/main.go          # 服务入口
├── etc/myservice_dev.yaml    # 配置（按 {mode} 区分）
├── proto/                    # .proto 接口定义（IDL，按领域分文件，如 login/register）
├── pb/                       # protoc 由 proto/ 生成的 gRPC / gateway 代码（勿手改）
├── internal/
│   ├── config/config.go      # 配置定义与校验
│   ├── impl/impl.go          # 基础设施依赖（Redis/DB/Etcd/Cache）
│   ├── server/               # gRPC server + gateway handler 注册
│   ├── logic/                # 业务逻辑（按领域分包）
│   ├── models/               # 数据访问（GORM + Redis）
│   └── vars/                 # 服务内变量（缓存键前缀等）
└── test/                     # 接口联调测试（不参与服务构建）
    ├── grpc/main.go          # gRPC 客户端调用示例（含 metadata / 超时控制）
    └── login.http            # HTTP RESTful 请求样例（经 grpc-gateway）
```

三者关系：`proto/` 是接口契约源，改协议后由 `protoc` 重新生成 `pb/`；`test/` 是独立目录，用 gRPC 客户端或 `.http` 文件对联调环境做验证，不属于服务运行时代码。

### 2.2 配置：`internal/config/config.go`

用 `conf.Base` 内联通用字段，其余按段定义；`conf.New` 加载后做端口/IP 校验与必填校验。

```go
package config

import (
    "net"
    "time"

    "github.com/bsm-infra/core/conf"
    _vars "github.com/bsm-infra/core/vars"
)

var Spec SrvConfig

type SrvConfig struct {
    conf.Base    `yaml:",inline"`
    Databases    *conf.DBConf            `yaml:"Databases"`
    MicroService *conf.MicroServiceConf  `yaml:"MicroService"`
    Gateway      *conf.GatewayConf       `yaml:"Gateway"`
    Etcd         *conf.EtcdConf          `yaml:"Etcd"`
    Rpc          map[string]conf.RpcConf `yaml:"Rpc"`
    Token        struct{ Expire int `yaml:"Expire"` } `yaml:"Token"`
}

func New(srvKey string) {
    conf.New(srvKey, &Spec)                    // 加载 YAML + 环境变量替换
    Spec.Port   = conf.CheckPort(Spec.Port)    // 端口为空则随机分配
    Spec.BindIP = conf.CheckIP(Spec.BindIP)    // IP 为空则取本机
    Spec.Addr   = net.JoinHostPort(Spec.BindIP, Spec.Port)
    conf.NotNil(Spec.Service, Spec.Cache)      // 必填校验

    // JWT 过期时间写入全局变量，供 middleware / token 使用
    if Spec.Token.Expire > 0 {
        _vars.JwtExpire = time.Duration(Spec.Token.Expire) * time.Second
    }
    conf.PrintInfo(Spec.Addr)
}
```

### 2.3 基础设施装配：`internal/impl/impl.go`

用 `with.*` 快速构建 Redis / 数据库 / etcd / 内存缓存，存为包级依赖供各层使用。

```go
package impl

import (
    "myservice/internal/config"

    "github.com/bsm-infra/core/cache/memory"
    "github.com/bsm-infra/core/cache/redis"
    "github.com/bsm-infra/core/with"
    clientv3 "go.etcd.io/etcd/client/v3"
    "gorm.io/gorm"
)

var (
    MemoryService *memory.Cache
    RedisService  *redis.RedisClient
    DBService     *gorm.DB
    EtcdService   *clientv3.Client
)

func NewImpl() {
    MemoryService = with.Memory(nil)                     // TTL 内存缓存
    RedisService  = with.RedisCache(config.Spec.Cache)    // Redis
    DBService     = with.Databases(config.Spec.Databases, nil) // GORM
    EtcdService   = with.Etcd(config.Spec.Etcd)           // etcd（微服务注册用）
}
```

### 2.4 Server 注册：`internal/server/new.go`

创建 `grpc.Server`，注册 pb 服务；独立运行时额外注册 health / reflection；同时准备 gateway mux。

```go
package server

import (
    "context"

    pb "myservice/pb"
    gwRuntime "github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
    "google.golang.org/grpc"
    "google.golang.org/grpc/health"
    "google.golang.org/grpc/health/grpc_health_v1"
    "google.golang.org/grpc/reflection"
)

type Server struct {
    Grpc   *grpc.Server
    Ctx    context.Context
    Mux    *gwRuntime.ServeMux
    Health *health.Server
}

func New(grpcServ *grpc.Server) *Server {
    standalone := grpcServ == nil
    if standalone {
        grpcServ = grpc.NewServer()
    }
    srv := &Server{
        Ctx:    context.Background(),
        Grpc:   grpcServ,
        Mux:    gwRuntime.NewServeMux(),
        Health: health.NewServer(),
    }
    // 注册业务 gRPC 服务
    pb.RegisterFooServer(srv.Grpc, NewFooServer())
    if standalone {
        srv.Health.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)
        grpc_health_v1.RegisterHealthServer(srv.Grpc, srv.Health)
        reflection.Register(srv.Grpc)
    }
    return srv
}
```

gateway handler 单独注册（便于聚合入口统一注册）：

```go
func RegisterGateway(ctx context.Context, mux *gwRuntime.ServeMux) error {
    return pb.RegisterFooHandlerServer(ctx, mux, NewFooServer())
}
```

### 2.5 服务入口：`cmd/main/main.go`

串起配置 → 依赖 → server → `service.New` → 启动/停止。

```go
package main

import (
    "myservice/internal/config"
    "myservice/internal/impl"
    "myservice/internal/server"
    "github.com/bsm-infra/core/service"
)

const ServiceKey = "Myservice"

func main() {
    config.New(ServiceKey)
    impl.NewImpl()

    s := server.New(nil)
    srv := service.New(s.Grpc, &service.Options{
        Addr:        config.Spec.Addr,
        MsConf:      config.Spec.MicroService, // Enable=true 时注册到 etcd
        EtcdClient:  impl.EtcdService,
        GatewayCtx:  s.Ctx,
        GatewayConf: config.Spec.Gateway,      // Enable=true 时启动 HTTP 网关
        GatewayMux:  s.Mux,
    })
    // srv.Use(models.InitData)   // 可选：启动前初始化数据
    defer srv.Stop()
    srv.Start()                    // 启动 gRPC（+ etcd 注册 + HTTP 网关），内部阻塞
}
```

### 2.6 业务逻辑：`internal/logic/...`

业务层使用 `errcode` 返回统一错误、`printer` 打印日志、`token` 签发 JWT。

```go
func Login(ctx context.Context, account, password string) (string, error) {
    if account == "" || password == "" {
        return "", errcode.ErrInvalidArgument
    }
    // 会话令牌：密钥取自 env.Runtime.JwtSecretKey（16/24/32 字节）
    tok, err := token.New(env.Runtime.JwtSecretKey).
        GenerateJwt(userID, identity, client, role, nil, map[string]string{"rights": "admin"})
    if err != nil {
        return "", err
    }
    return tok, nil
}
```

会话吊销钩子（JWT 校验通过后回调，可选）：在 `init()` 中设置 `vars.TokenRevocationChecker`，用 Redis 缓存判定 token 是否为当前会话，实现"改密/新登录使旧 token 失效"。返回非 nil 错误即拒绝。

### 2.7 配置样例：`etc/myservice_dev.yaml`

```yaml
Service: myservice
Port: 12426
Gateway:
  Enable: true
  Port: 12425
Databases:
  Driver: postgres
  Source:
    - host=127.0.0.1 user=postgres password=CHANGE_ME dbname=bsm_dev port=5432 sslmode=disable TimeZone=Asia/Shanghai
Cache: redis://null:CHANGE_ME@127.0.0.1:19379/
MicroService:
  Enable: false
  Anonymous:
SecretKey: CHANGE_ME
Token:
  Expire: 86400
# Etcd:                      # MicroService.Enable=true 时必填
#   Endpoints: [127.0.0.1:2379]
```

---

## 3. 模块与 API 速查

> 约定：`...time.Duration` 形式的可变参数表示"可选超时，只取第一个"。`any` 即 `interface{}`。

### 3.1 utils — 通用工具

导入：`github.com/bsm-infra/core/utils`

**字符串 / 数值转换**（`convert.go`）

| 函数 | 说明 |
|------|------|
| `String2Int(s string) int` | 字符串转 int，失败返回 0 |
| `String2Int64(s string) int64` | 字符串转 int64，失败返回 0 |
| `String2Float64(s string) float64` | 字符串转 float64，失败返回 0 |
| `String2Float32(s string) float32` | 字符串转 float32，失败返回 0 |
| `Int2String(n int) string` | int 转字符串 |
| `Int642String(n int64) string` | int64 转字符串 |
| `Float64ToString(f float64, prec ...int) string` | float64 转字符串，可指定精度 |
| `Float32ToString(f float32, prec ...int) string` | float32 转字符串，可指定精度 |
| `BinaryToDecimal(s string) int` | 二进制字符串转十进制 |
| `AnyToString(v any) string` | 任意值转可读字符串（解引用指针、支持 Stringer） |
| `AnyToInt(v any) int` | 动态类型转 int |
| `AnyToFloat64(v any) float64` | 动态类型转 float64 |

**泛型集合工具**（`collection.go`，Go 1.21+）

| 函数 | 说明 |
|------|------|
| `Map[S, T any](in []S, fn func(S) T) []T` | 映射转换，保序 |
| `Filter[T any](in []T, fn func(T) bool) []T` | 过滤，保序 |
| `Contains[T comparable](in []T, target T) bool` | 是否包含 |
| `Unique[T comparable](in []T) []T` | 去重，保首次顺序 |
| `Chunk[T any](in []T, size int) [][]T` | 按大小分块 |
| `Keys[K comparable, V any](m map[K]V) []K` / `Values[...]` | map 键/值列表 |
| `First[T any](in []T, fn func(T) bool) (T, bool)` | 首个匹配元素 |
| `Any[T any](in []T, fn func(T) bool) bool` | 是否存在匹配元素 |
| `Reduce[T, R any](in []T, init R, fn func(R, T) R) R` | 归约 |

**泛型指针工具**（`pointer.go`）

| 函数 | 说明 |
|------|------|
| `Ptr[T any](v T) *T` | 取地址，便于字面量内使用 |
| `Deref[T any](p *T) T` / `DerefOr[T](p, def)` | 解引用（nil 安全） |
| `Coalesce[T any](ptrs ...*T) *T` | 返回首个非 nil 指针 |

**数组去重 / 格式化**（`array.go` / `fmt.go` / `ext.go`）

`ArrayInString` / `ArrayInInt`、`ArrayRemoveRepeatString` / `ArrayRemoveRepeatInt`、`FloatRound` / `FloatRoundString`、`RateToFloat64`（`"12.5%"` → `0.125`）、`If(cond, a, b)`、`FirstToUpper`、`ParseParams`、`MustString`（工作区名校验）。

**身份标识**（`identity.go` / `random.go`）

| 函数 | 说明 |
|------|------|
| `UUID() string` | UUID v7 字符串（标准库 `uuid`） |
| `RandomString(n)` / `RandomPureString(n)` / `RandomPureUpString(n)` / `RandomNumber(n)` | 非安全随机字符串 |
| `CryptoRandomBytes(n) ([]byte, error)` | 密码学安全随机字节 |
| `CryptoRandomHex(n)` / `CryptoRandomBase64(n)` | 安全随机的 Hex / Base64（适合密钥、Token） |

**哈希/口令**（`crypto.go`）：`Md5(s)`、`Sha256(s, key)`（HMAC-SHA256）、`BcryptHash(plain)`、`BcryptVerify(hash, plain)`。

**时间**（`time.go`）：`Time2String(layout, t)`、`String2Time(layout, s)`。

**网络工具**（`net.go`）——所有 HTTP 请求默认 30 秒超时，支持可选超时参数：

| 函数 | 说明 |
|------|------|
| `IsPublicIP(s) bool` / `IsPrivateIP(s) bool` | 公网/私网判定（覆盖 IPv6 ULA、CGNAT） |
| `GetLocationIP() string` / `LocalIPv4s() ([]string, error)` / `GetOutBoundIP() (string, error)` | 本机/外网 IP |
| `HttpGet(url, ...timeout) ([]byte, error)` | GET |
| `HttpPost(url, header, data, ...timeout)` | POST |
| `HttpPostJSON(url, header, data map[string]any, ...timeout)` | POST JSON |
| `HttpPut` / `HttpPatch` / `HttpDelete` | PUT / PATCH / DELETE（签名同 HttpPost） |
| `HttpRequestJSON(method, url, header, data any, ...timeout)` | 任意方法 + JSON 体 |
| `HttpRequest(r *http.Request, ...timeout)` | 执行自定义请求 |
| `DownloadFile(url, saveTo, progressCb, ...timeout) error` | 带进度回调的下载（默认 5 分钟） |

常量：`DefaultHTTPTimeout`(30s)、`DefaultDownloadTimeout`(5min)、`DefaultBufferSize`(32KB)。

**文件 / 目录**（`file.go` / `dir.go`）：`StringToFile`、`CopyFile`、`FileSize`、`FileTreeByFilter`、`FileTreeBySelect`、`PathExists`、`CreateDir`、`GetRunPath`、`GetCurrentPath`。

**二维码**（`qrcode.go`）：`GenerateQRCode`、`GenerateQRCodeBytes`、`GenerateQRCodeBase64`、`GenerateQRCodeDataURL`、`GenerateQRCodeWithConfig`、`GenerateQRCodeWithLogo`、`BatchGenerateQRCode`、`SaveQRCodeBytes`；配置类型 `QRCodeConfig` 与纠错级别 `QRCodeErrorLevel{Low,Medium,Quartile,High}`。

**定时**（`ticker.go`）：`SetTimeout(f, seconds) context.CancelFunc`、`SetInterval(f, delay) chan bool`（向 channel 发送或 close 以停止）。

### 3.2 conf / env — 配置与环境

导入：`conf`、`env`

- `conf.New(srvKey string, cfg any)` — 加载 YAML 到配置结构体（含环境变量替换）。
- `conf.NotNil(values ...string)` — 校验必需项，为空则终止进程。
- `conf.PrintInfo(addr string)` / `conf.CheckPort(port)` / `conf.CheckIP(ip)` / `conf.InitLoggerConf(*LogConf) *LogConf`。
- `env.NewEnv() *types.RuntimeEnv` — 初始化运行时环境。
- `env.GetEnvDefault(key, def string) string` — 带默认值的环境变量读取。

常用配置类型（包 `conf`）：`Base`、`DBConf`、`MicroServiceConf`、`GatewayConf`、`EtcdConf`、`MqConf`、`RpcConf`、`OssConf`、`LogConf`、`MemoryCacheConf` 等；通用类型在 `types` 包（`RuntimeEnv`、`SqlOptions`、`JwtClaims` 等）。

### 3.3 crypto — 加密解密

四个子包：

| 包 | 用途 | 主要 API |
|----|------|----------|
| `crypto/aes` | AES 加解密 | `AESGCMEncrypt/Decrypt`（推荐，返回带 nonce 的 Hex）、`Encrypt/Decrypt`（CBC）、`AesEncryptECB/AesDecryptECB`、`AesKeyCheck` |
| `crypto/rsa` | RSA | `RSAGenKey(bits)`、`Encrypt(pubkey, data)`、`EncryptWithPublicKey(pem, text)`、`Decrypt(prikey, data)` |
| `crypto/token` | JWT | `New(secret).GenerateJwt(...)`、`ParseJwt(token)`、`IsExpired(token)` |
| `crypto/encipher` | AES 令牌 | `New(secret)`（初始化全局密钥）、`GenerateTokenAes(...)`、`ParseTokenAes(token)`、`AesEncryptCBC/AesDecryptCBC`、`PKCS7Padding/PKCS7UnPadding` |

JWT 生成示例：

```go
tok, err := token.New(secretKey /* 16/24/32 字节 */).
    GenerateJwt(userID, identity, client, role, owner, extendMap)
claims, err := token.New(secretKey).ParseJwt(tok)
```

> 安全说明：`ParseJwt` 仅接受 HMAC（HS256 族）签名；`AESGCM*` 为推荐用法。

### 3.4 database — 数据库

导入：`database`、`database/sql`、`database/elastic`

| 函数 | 说明 |
|------|------|
| `database.NewDatabase(driver string, dsn []string, opts *types.SqlOptions) (*gorm.DB, error)` | 按驱动创建连接（mysql/postgres 等） |
| `database.NewMysql(dsn, opts)` / `database.NewPostgres(dsn, opts)` | 指定数据库 |
| `database.AppendMigrate(table any)` / `database.MigrateNames() []string` | 迁移表注册与列表 |
| `sql.DefaultOptions()` / `sql.SetOptions(idle, open, connMax, migrate, logStout, debug)` | 连接池选项 |
| `sql.NewPostgreSql(dsn, opts)` | PostgreSQL 连接 |
| `sql.Like(key, val)` / `sql.Likes(map)` | 构造 LIKE 条件 |
| `elastic.NewElastic(endpoints, user, pass)` | ES 客户端（`CreateDocument`/`Batch`/`Search`/`Delete`/`DeleteByQuery`） |

标准模型（`types` 包）：`Std_IICUDS`、`Std_ICUD`、`Std_Passport`、`Std_Owner`（含 ID/时间戳/软删除字段）。

### 3.5 cache — 缓存

| 包 | 说明 | 主要 API |
|----|------|----------|
| `cache/redis` | Redis 封装 | `New(dsn, hashRadix)`、`NewWithContext(ctx, dsn, radix)`、`Hash(s)`、`(*RedisClient).BuildKey/Get/Set/Delete/ClearAllCache` |
| `cache/memory` | 纯标准库 TTL 内存缓存 | `New(defaultExpire, cleanupInterval)`、`Set/Get/Delete/Items/ItemCount/Flush/DeleteExpired/Stop` |
| `cache/mapsync` | 并发安全泛型 Map | `NewMapString()`、`NewMapInt()`、`NewMapFloat()`、`NewMap[T]()`；方法 `Set/Get/Del/Keys/All` |

### 3.6 queue — 消息队列

导入：`queue/nats`

- `NewNats(endpoints []string, space string) (*Nats, error)` — 创建 NATS/JetStream 客户端。
- `NatsNew(endpoints, space) (natsgo.JetStreamContext, error)`
- `(*Nats).Subscribe(topic string, do func([]byte)) error`
- `(*Nats).Producer(topic string, data []byte) error`

### 3.7 middleware — HTTP 中间件

导入：`middleware`（基于 gin）

- `JwtAuth(timeVerify bool) gin.HandlerFunc` — JWT 认证；`timeVerify=true` 时校验过期。支持可选会话吊销钩子 `vars.TokenRevocationChecker(identity, token) error`。
- `ParseAuth(c *gin.Context) (*types.JwtClaims, error)` — 从上下文取登录信息。
- `Cors() gin.HandlerFunc` — 跨域（允许常用方法与请求头）。
- `Mode(app *gin.Engine)` — 设置 gin 运行模式。

### 3.8 infra — 统一响应/日志/健康检查

导入：`infra`

- `infra.Response`（类型 `Reply`）：`Success(ctx, data)`、`Error(ctx, err)`。响应结构 `{code, message, details, timeseq}`，`Error` 会自动映射 gRPC 状态码；两者均按请求构造独立值，并发安全。
- `infra.Health(ctx *gin.Context)` — 健康检查，返回 `"ok"`。
- `infra.PushLog(endpoint, []*LogItem)` — 异步上报操作日志。
- `infra.FTS.SaveTo(buf *bytes.Buffer, header map[string]string) (string, error)` — 上传二进制到 FTS（默认 30s 超时）。操作日志类型见 `infra.LogType*` 常量。

### 3.9 service / with — 服务与装配

导入：`service`、`with`

- `service.New(srv *grpc.Server, opts *Options) *Service` — 创建服务；`Start()` / `Stop()` / `Gateway(grpcAddr, httpAddr)` / `Use(initFunc)`。
- `service.Addr(ip string, port int) string`、`service.FoundGrpcMethods(s) []string`、`service.RegisterService(...)`、`service.ParseMetaCtx(ctx, opts)`。
- `with.RedisCache(cfg)` / `with.Memory(cfg)` / `with.Etcd(cfg)` / `with.Databases(cfg, opts)` — 常用组件的快速装配函数。

### 3.10 errcode — 错误码

导入：`errcode`

- `NewError(code, msg)` / `ErrFatal(code, msg)` / `ErrNotFound(code, msg)` — 创建带 gRPC 状态码的错误（后两者等价于 `NewError`）。
- `IsErr(err, target) bool` — 按状态码比较。
- `String(err, msg)` — 在错误上追加信息并保留原状态码。
- 预定义错误变量：`ErrEmpty`、`ErrInternal`、`ErrPermission`、`ErrRecordNotFound`、`ErrToken*`、`ErrDB`/`ErrRedis`/`ErrMq` 等。

### 3.11 其它模块

| 包 | 用途 |
|----|------|
| `logger` | 结构化日志（`New`/`InitLogger`/`NewLogger`，实例与包级 `Debug/Info/Warn/Error/Fatal` 方法，`SetLevel`/`GetLevel`/`Close`） |
| `printer` | 终端彩色打印 `Info/Warn/Success/Error/Json` |
| `vars` | 全局变量：`ServiceKey`、`HostName`、`VERSION`、`BUILD_TIME`、`GO_VERSION`、`JwtExpire`、`TokenRevocationChecker` |
| `types` | 通用类型：`RuntimeEnv`、`SqlOptions`、`JwtClaims`、`Std_*` 模型等 |
| `third` | 第三方集成：`WeChatDecrypt(sessionKey, encryptedData, iv)`（微信数据解密）、`WeChatPKCS7Unpad` |
| `licence` | 许可证：`CheckLicence`、`LoadLicenceFromFile`、`DecodeLicence`、`BuildLicence`、`GetMachineCode` 等 |

---

## 4. 错误码一览

错误码通过 `status.New(codes.Code(code), msg)` 映射为 gRPC 状态码。预定义码段：

| 码段 | 类别 | 示例 |
|------|------|------|
| 1001–1004 | 请求头 | `ErrHeaderRequestId`(1001)、`ErrHeaderAuthorization`(1002)、`ErrHeaderSecretKey`(1003)、`ErrHeaderMustParams`(1004) |
| 1101–1112 | 业务错误 | `ErrEmpty`(1101)、`ErrInternal`(1107)、`ErrRecordNotFound`(1112) |
| 1301–1314 | Token 认证 | `ErrTokenAuthNotFound`(1301)、`ErrTokenAuthExpire`(1308)、`ErrTokenParse`(1314) |
| 1501–1507 | 基础设施 | `ErrDB`(1501)、`ErrRedis`(1502)、`ErrMq`(1503)、`ErrEtcd`(1507) |
| 1700+ | gRPC 标准 | `ErrCanceled`(1702)、`ErrInvalidArgument`(1704)、`ErrDeadlineExceeded`(1705)、`ErrUnauthenticated`(1715) |

> 全部映射见 `errcode.AllErrors`。

---

## 5. AI / 工具调用指南

面向 AI 编码助手的快速索引（包名 → 导入路径 → 能力）：

```
github.com/bsm-infra/core/utils          → 转换/集合/指针/随机/哈希/网络/文件/二维码/定时
github.com/bsm-infra/core/conf           → YAML 配置加载与校验
github.com/bsm-infra/core/env            → 运行时环境（BSM_* 变量）
github.com/bsm-infra/core/crypto/aes     → AES GCM/CBC/ECB
github.com/bsm-infra/core/crypto/rsa     → RSA 密钥与加解密
github.com/bsm-infra/core/crypto/token   → JWT 生成/解析/过期校验
github.com/bsm-infra/core/crypto/encipher→ AES 令牌与 PKCS7
github.com/bsm-infra/core/database       → GORM 连接与迁移
github.com/bsm-infra/core/database/sql   → SQL 选项与条件构造
github.com/bsm-infra/core/database/elastic → Elasticsearch
github.com/bsm-infra/core/cache/memory   → TTL 内存缓存
github.com/bsm-infra/core/cache/redis    → Redis 缓存
github.com/bsm-infra/core/cache/mapsync  → 并发安全泛型 Map
github.com/bsm-infra/core/queue/nats     → NATS/JetStream
github.com/bsm-infra/core/middleware     → JWT/CORS/模式中间件
github.com/bsm-infra/core/infra          → 统一响应/健康/日志/FTS
github.com/bsm-infra/core/service        → gRPC 服务启动与注册
github.com/bsm-infra/core/with           → 组件快速装配
github.com/bsm-infra/core/errcode        → 错误码与错误构造
github.com/bsm-infra/core/logger         → 结构化日志
github.com/bsm-infra/core/printer        → 终端彩色打印
github.com/bsm-infra/core/vars           → 全局变量与钩子
github.com/bsm-infra/core/types          → 通用数据类型
github.com/bsm-infra/core/third          → 微信等第三方工具
github.com/bsm-infra/core/licence        → 许可证管理
```

调用约定：

1. **优先使用标准库能力**：UUID 用 `utils.UUID()`（标准库 v7）、内存缓存用 `cache/memory`、`If(cond,a,b)` 可用于简单三元选择。
2. **HTTP 请求一律带超时**：`utils.Http*` 默认 30 秒，可传第二参数覆盖；下载默认 5 分钟。
3. **安全敏感场景用 `CryptoRandom*`**，不要用 `RandomString` 等非安全随机。
4. **错误处理**：库内错误多为 gRPC `status` 错误，用 `errcode.IsErr` 按码比较，用 `errcode.String` 追加上下文。
5. **确定性构造**：需要随机端口/本机 IP 时用 `conf.CheckPort` / `conf.CheckIP`。

---

## 许可证

本项目采用私有许可证，请确保已获得相应授权。

## 贡献

欢迎提交 Issue 和 Pull Request 改进本项目。
