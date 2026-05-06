# Gin文档系统

gin文档系统,特点有：

1,项目启动时自动生成文档,无需像go-swagger手动执行生成执令  
2,gin的路由改造,路由方法自动绑定声明的参数和返回类型   
3,简化注释编写,把自然注释生成文档描述   
4,knife4j-vue3文档系统集成

### gin的路由改造,路由方法自动绑定声明的参数和返回类型

```shell
// 修改用户
func PostUser(c *gin.Context, req PostUserReq) (*Result[UserResp], error) {
	return &Result[UserResp]{
		Code:    200,
		Message: "OK",
		Data:    UserResp{ID: req.ID, Name: "张三"},
	}, nil
}
```

### 简化注释编写,把自然注释生成文档描述

* 结构体注释编写

```shell
type GetUserPageListReq struct {
	PageSize
	ID   string `json:"id" binding:"required"` //ID的后面注释1
	Name string `json:"name"`                  //用户名注释
	Age  int    `json:"age"`                   //年龄
}
```

* 方法上的注释(基础版本), 方法上的普通注释自动作为 @Summary

```shell
// 修改用户
func PostUser(c *gin.Context, req PostUserReq) (*Result[UserResp], error) 
```

* 方法上的注释,兼容版本(待实现)

```shell
// @Summary 修改用户
// @Description 修改用户的描述
func PostUser(c *gin.Context, req PostUserReq) (*Result[UserResp], error) 
```

### knife4j-vue3文档系统集成

![img.png](img.png)