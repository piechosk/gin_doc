package dto

type GetUserReq struct {
	ID string `path:"id" binding:"required"` //path中的id是/user/:id 绑定的id, 请求如:api/v1/user/2344
}

type PageSize struct {
	PageNo   int `json:"page_no"`   //页码
	PageSize int `json:"page_size"` //每页条数
}

type GetUserPageListReq struct {
	PageSize
	ID   string `json:"id" binding:"required"` //ID的后面注释1
	Name string `json:"name"`                  //用户名注释
	Age  int    `json:"age"`                   //年龄
}

type PostUserReq struct {
	ID   string `json:"id" binding:"required"` //ID的后面注释2
	Name string `json:"name"`                  //用户名注释
	Age  int    `json:"age"`                   //年龄
}
type Result[T any] struct {
	Code    int    `json:"code"`    //返回编码200为成功,其它编号为异常
	Message string `json:"message"` //返回错误信息
	Data    T      `json:"data"`    //返回的数值
}

type UserResp struct {
	ID   string `json:"id"`   //ID的后面注释
	Name string `json:"name"` //用户名注释
}
