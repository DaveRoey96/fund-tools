# 基金工具 - 构建脚本

.PHONY: all build run clean build前端 build后端

# 默认目标：构建完整应用
all: build

# 1. 构建前端
build前端:
	@echo "构建前端..."
	cd web && npm run build

# 2. 复制前端文件到嵌入目录
copy-dist: build前端
	@echo "复制前端文件..."
	@if [ ! -d "cmd/server/web_dist" ]; then mkdir cmd/server/web_dist; fi
	rm -rf cmd/server/web_dist/*
	cp -r web/dist/* cmd/server/web_dist/

# 3. 构建后端（包含前端）
build: copy-dist
	@echo "构建后端..."
	cd cmd/server && go build -o ../fund-server.exe .

# 4. 运行
run: build
	@echo "启动服务..."
	start "" fund-server.exe

# 5. 清理
clean:
	@echo "清理构建文件..."
	rm -rf cmd/server/web_dist
	rm -f fund-server.exe

# 6. 仅构建后端（不重新构建前端）
build后端:
	@echo "仅构建后端..."
	cd cmd/server && go build -o ../fund-server.exe .

# 7. 启动开发前端
dev前端:
	cd web && npm run dev

# 8. 启动开发后端
dev后端:
	cd cmd/server && go run main.go
