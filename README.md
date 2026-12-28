# even-app

## 项目结构

以下列出主要源码目录和常用入口，省略依赖和构建产物。

```text
even-app/
├── main.go                     # 嵌入前端和托盘资源，启动桌面应用
├── go.mod                      # Go 模块与依赖
├── Taskfile.yml                # Wails 开发、构建和打包任务入口
├── build/                      # 各平台构建配置、应用图标和打包资源
│   └── darwin/                 # macOS 打包、签名和链接脚本
├── frontend/
│   ├── src/
│   │   ├── main.tsx            # React 入口
│   │   ├── App.tsx             # 主窗口、导航和功能页面
│   │   ├── TerminalInput.tsx   # 终端输入
│   │   └── simulator.ts        # Canvas 眼镜预览
│   └── bindings/               # Wails 自动生成的 Go 服务绑定
├── internal/desktop/
│   ├── app.go                  # Wails 窗口、托盘和服务注册
│   ├── evenservice.go          # 眼镜连接、容器布局和显示推送
│   ├── miniapp_setup.go        # 注册 Miniapp，接入桌面服务
│   ├── miniapp_visibility.go   # Miniapp 显示设置和菜单排序
│   ├── statusmonitor.go        # 读取 Hook 会话状态和事件流
│   ├── agentview.go            # 终端、会话列表和完成页排版
│   ├── terminal_keyboard.go    # 桌面键盘输入与终端控制
│   ├── simulator.go            # 同步眼镜显示数据，启动原生模拟器
│   ├── buddy/                  # 列表宠物动画和帧图
│   ├── devicecache/            # 设备连接信息缓存
│   ├── mediaview/              # 媒体页面布局、封面和歌词渲染
│   ├── platform/               # Dock 控制和诊断日志
│   ├── statusicon/             # 状态图标和加载动画
│   └── textwidth/              # 字体度量、字距和文本截断
├── miniapps/
│   ├── miniapp.go              # Miniapp 公共接口
│   ├── codex/                  # Codex 会话浏览
│   ├── game/                   # 游戏
│   ├── globe/                  # 地球仪
│   ├── media/                  # 媒体状态和播放控制
│   └── terminal/               # 终端会话和命令交互
├── assets/                     # 媒体资源
├── scripts/                    # Hook 安装、状态写入和模拟器打包脚本
└── docs/                       # SDK 集成与协议说明
```

## 内置眼镜预览

右侧任务页面在主窗口的 Canvas 内渲染，不启动外部模拟器进程。
Go 将成功发送到眼镜的文本、容器参数和 BMP 图标直接同步给预览组件，
因此布局、边框和图标复用真机数据。当前预览范围是任务状态页面，
不包含手动图片、列表或 Dashboard。它不是眼镜画面回传，Canvas 字体栅格化
与眼镜 LVGL 字体可能略有差异，最终显示仍以真机为准。

需要核对官方 LVGL 效果时，可在预览工具栏点击“打开原生模拟器”。该操作才会
启动随应用打包的官方模拟器进程；应用启动及内置预览不会自动启动它。

开发时先在 `frontend` 运行 `npm install` 和 `npm run build`。

验证：

```sh
go test ./...
```
