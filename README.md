**前台小程序**：https://github.com/cjsakana/gym-reservation-miniprogarm   
**后台web**：https://github.com/cjsakana/grs-admin-vue

# 启动
- 启动项目前，请确保已安装go环境，并配置好GOPATH和GOROOT
- 进入项目目录：`cd gym-reservation`
- 配置环境变量：`go mod tidy`
- 编写对应的config-dev.yaml文件，并将其放到项目根目录下
  - 如果是生产环境，请配置gin为release模式，并修改配置文件为`config-prod.yaml`
- 启动项目：`go run main.go`；也可以先编译`go build main.go`，再执行
- 对于后台管理员账号，请先编译项目为可执行文件`go build main.go`
- 对应的 flag 可使用`可执行文件 -h`，查看提示信息。前提配置好环境，里面有数据库导入导出
