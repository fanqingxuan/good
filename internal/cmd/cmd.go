package cmd

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"

	"demo/internal/controller/calculator"
	"demo/internal/controller/category"
	"demo/internal/controller/customattr"
	"demo/internal/controller/hello"
	"demo/internal/controller/order"
	"demo/internal/controller/product"
	"demo/internal/controller/unit"
	"demo/internal/controller/user"
)

var (
	Main = gcmd.Command{
		Name:  "main",
		Usage: "main",
		Brief: "start http server",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			s := g.Server()

			// 配置静态文件服务 - 前端构建文件
			s.SetServerRoot("frontend/dist")
			s.SetIndexFolder(true)

			s.Group("/", func(group *ghttp.RouterGroup) {
				group.Middleware(ghttp.MiddlewareHandlerResponse)
				group.Middleware(ghttp.MiddlewareCORS)

				// 示例接口
				group.Bind(
					hello.NewV1(),
				)

				// API v1 路由组
				group.Group("/api/v1", func(group *ghttp.RouterGroup) {
					// 用户相关（登录不需要认证）
					group.Bind(
						user.NewV1(),
					)

					// 分类管理
					group.Bind(
						category.NewV1(),
					)

					// 产品管理
					group.Bind(
						product.NewV1(),
					)

					// 单位管理
					group.Bind(
						unit.NewV1(),
					)

					// 自定义属性管理
					group.Bind(
						customattr.NewV1(),
					)

					// 订单管理
					group.Bind(
						order.NewV1(),
					)

					// 计算器设备映射管理
					group.Bind(
						calculator.NewV1(),
					)
				})
			})
			s.Run()
			return nil
		},
	}
)
