# 初相见 Android

## 使用方式

1. Fork / Clone 此仓库到 GitHub
2. 在 `backend/.env` 中填入你的 API Key
3. GitHub 会自动开始编译（Actions 页面可查看进度）
4. 编译完成后，在 Actions 页面下载 APK
5. 安装到手机即可使用

## 手动编译

```bash
# 1. 编译 Go 后端
cd backend
GOOS=android GOARCH=arm64 go build -o ../android-app/app/src/main/assets/chuxiangjian_android -ldflags="-s -w" ./cmd/server/

# 2. 复制 .env
cp .env ../android-app/app/src/main/assets/.env

# 3. 编译 APK
cd ../android-app
gradle assembleRelease
# APK 在 android-app/app/build/outputs/apk/release/
```

## 目录结构

```
chuxiangjian-android/
├── backend/                    # Go 后端源码
├── android-app/                # Android 项目
├── .github/workflows/build.yml # GitHub Actions 配置
└── README.md
```
