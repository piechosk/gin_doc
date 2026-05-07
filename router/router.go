package router

import (
	"fmt"
	"net/http"
	"reflect"
	"regexp"
	"runtime"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// RouteInfo 路由元数据
type RouteInfo struct {
	Method       string
	Path         string      // 完整路径（含分组前缀）
	ReqType      interface{} // 请求结构体零值
	RespType     interface{} // 响应结构体零值
	HandlerName  string      // 处理函数短名（不含包路径），用于提取注释
	ReceiverType string      // 方法接收者类型名，用于提取 @Tag
}

// RouteCollector 路由收集器接口
type RouteCollector interface {
	AddRoute(method, path string, handler gin.HandlerFunc, reqType, respType interface{})
}

// handlerNameSetter 内部接口，供泛型注册函数通过反射写入 HandlerName，不对外暴露
type handlerNameSetter interface {
	setLastHandlerName(name string)
	setLastReceiverType(name string)
}

// RouteRegistry 根路由注册器（同时也是根 Group）
type RouteRegistry struct {
	engine    *gin.Engine
	routes    []RouteInfo
	rootGroup *gin.RouterGroup
}

// NewRouteRegistry 创建注册器
func NewRouteRegistry(engine *gin.Engine) *RouteRegistry {
	rootGroup := engine.Group("/")
	return &RouteRegistry{
		engine:    engine,
		routes:    make([]RouteInfo, 0),
		rootGroup: rootGroup,
	}
}

// AddRoute 实现 RouteCollector 接口（根路由注册）
func (r *RouteRegistry) AddRoute(method, path string, handler gin.HandlerFunc, reqType, respType interface{}) {
	r.engine.Handle(method, path, handler)
	r.routes = append(r.routes, RouteInfo{
		Method: method, Path: path, ReqType: reqType, RespType: respType,
	})
}

func (r *RouteRegistry) setLastHandlerName(name string) {
	if len(r.routes) > 0 {
		r.routes[len(r.routes)-1].HandlerName = name
	}
}

func (r *RouteRegistry) setLastReceiverType(name string) {
	if len(r.routes) > 0 {
		r.routes[len(r.routes)-1].ReceiverType = name
	}
}

// Use 根组中间件
func (r *RouteRegistry) Use(handlers ...gin.HandlerFunc) {
	r.rootGroup.Use(handlers...)
}

// Group 创建子分组
func (r *RouteRegistry) Group(relativePath string, handlers ...gin.HandlerFunc) *RouteGroup {
	rg := r.engine.Group(relativePath, handlers...)
	return &RouteGroup{rg: rg, registry: r}
}

// Routes 返回所有路由元数据（供文档生成）
func (r *RouteRegistry) Routes() []RouteInfo {
	return r.routes
}

// RouteGroup 路由分组
type RouteGroup struct {
	rg       *gin.RouterGroup
	registry *RouteRegistry
}

// Use 分组中间件
func (g *RouteGroup) Use(handlers ...gin.HandlerFunc) {
	g.rg.Use(handlers...)
}

// Group 基于当前分组创建子分组
func (g *RouteGroup) Group(relativePath string, handlers ...gin.HandlerFunc) *RouteGroup {
	rg := g.rg.Group(relativePath, handlers...)
	return &RouteGroup{rg: rg, registry: g.registry}
}

// AddRoute 实现 RouteCollector 接口（分组路由注册）
func (g *RouteGroup) AddRoute(method, path string, handler gin.HandlerFunc, reqType, respType interface{}) {
	g.rg.Handle(method, path, handler)
	fullPath := g.rg.BasePath() + path
	g.registry.routes = append(g.registry.routes, RouteInfo{
		Method: method, Path: fullPath, ReqType: reqType, RespType: respType,
	})
}

func (g *RouteGroup) setLastHandlerName(name string) {
	g.registry.setLastHandlerName(name)
}

func (g *RouteGroup) setLastReceiverType(name string) {
	g.registry.setLastReceiverType(name)
}

// ---------- 泛型路由注册函数 ----------

func GET[Req any, Resp any](c RouteCollector, relativePath string,
	handler func(*gin.Context, Req) (Resp, error)) {
	fn := WrapHandlerForParams(handler)
	c.AddRoute("GET", relativePath, fn, zero[Req](), zero[Resp]())
	setHandlerName(c, handler)
}

func POST[Req any, Resp any](c RouteCollector, relativePath string,
	handler func(*gin.Context, Req) (Resp, error)) {
	fn := WrapHandlerWithBody(handler)
	c.AddRoute("POST", relativePath, fn, zero[Req](), zero[Resp]())
	setHandlerName(c, handler)
}

func PUT[Req any, Resp any](c RouteCollector, relativePath string,
	handler func(*gin.Context, Req) (Resp, error)) {
	fn := WrapHandlerWithBody(handler)
	c.AddRoute("PUT", relativePath, fn, zero[Req](), zero[Resp]())
	setHandlerName(c, handler)
}

func DELETE[Req any, Resp any](c RouteCollector, relativePath string,
	handler func(*gin.Context, Req) (Resp, error)) {
	fn := WrapHandlerForParams(handler)
	c.AddRoute("DELETE", relativePath, fn, zero[Req](), zero[Resp]())
	setHandlerName(c, handler)
}

// setHandlerName 通过反射获取原始 handler 的函数短名，写入最后一条路由
var receiverTypeRe = regexp.MustCompile(`\(\*?(\w+)\)`)

func setHandlerName[Req any, Resp any](c RouteCollector, handler func(*gin.Context, Req) (Resp, error)) {
	ns, ok := c.(handlerNameSetter)
	if !ok {
		return
	}
	pc := reflect.ValueOf(handler).Pointer()
	fullName := runtime.FuncForPC(pc).Name()
	// 提取接收者类型名："example.com/m/handler.(*User).GetUser-fm" → "User"
	if m := receiverTypeRe.FindStringSubmatch(fullName); len(m) > 1 {
		ns.setLastReceiverType(m[1])
	}
	// fullName 形如 "example.com/m/handler.(*User).GetUser-fm"，取最后一段并去掉 -fm 后缀
	if idx := strings.LastIndex(fullName, "."); idx >= 0 {
		fullName = fullName[idx+1:]
	}
	fullName = strings.TrimSuffix(fullName, "-fm")
	ns.setLastHandlerName(fullName)
}

// ---------- 辅助函数 ----------

func zero[T any]() T { var v T; return v }

// WrapHandlerWithBody 绑定 JSON Body
func WrapHandlerWithBody[Req any, Resp any](fn func(*gin.Context, Req) (Resp, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req Req
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
			return
		}
		resp, err := fn(c, req)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
			return
		}
		c.JSON(http.StatusOK, resp)
	}
}

// WrapHandlerForParams 绑定 path/form 参数
func WrapHandlerForParams[Req any, Resp any](fn func(*gin.Context, Req) (Resp, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req Req
		if err := BindParams(c, &req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
			return
		}
		resp, err := fn(c, req)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
			return
		}
		c.JSON(http.StatusOK, resp)
	}
}

// BindParams 从 path/form 标签解析参数（支持 string/int/bool 等）
func BindParams(c *gin.Context, ptr interface{}) error {
	v := reflect.ValueOf(ptr).Elem()
	// 若 Req 本身是指针类型（如 *dto.GetUserReq），逐层解引用并按需分配
	for v.Kind() == reflect.Ptr {
		if v.IsNil() {
			v.Set(reflect.New(v.Type().Elem()))
		}
		v = v.Elem()
	}
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fv := v.Field(i)

		if tag := field.Tag.Get("path"); tag != "" {
			val := c.Param(tag)
			if val == "" && hasRequired(field) {
				return fmt.Errorf("path parameter %s is required", tag)
			}
			if val != "" {
				if err := setField(fv, val); err != nil {
					return fmt.Errorf("field %s: %w", field.Name, err)
				}
			}
		}

		if tag := field.Tag.Get("form"); tag != "" {
			val := c.Query(tag)
			if val == "" && hasRequired(field) {
				return fmt.Errorf("query parameter %s is required", tag)
			}
			if val != "" {
				if err := setField(fv, val); err != nil {
					return fmt.Errorf("field %s: %w", field.Name, err)
				}
			}
		}
	}
	return nil
}

func hasRequired(field reflect.StructField) bool {
	return strings.Contains(field.Tag.Get("binding"), "required")
}

func setField(fv reflect.Value, val string) error {
	switch fv.Kind() {
	case reflect.String:
		fv.SetString(val)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		i, err := strconv.ParseInt(val, 10, 64)
		if err != nil {
			return err
		}
		fv.SetInt(i)
	case reflect.Bool:
		b, err := strconv.ParseBool(val)
		if err != nil {
			return err
		}
		fv.SetBool(b)
	default:
		return fmt.Errorf("unsupported type %s", fv.Type())
	}
	return nil
}
