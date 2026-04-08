## 3. Git 从零流程

### 3.1 初始化仓库

```bash
git init
git branch -M main
```

> git branch -M main
> -M：这是 --move --force 的缩写。它的意思是强制重命名。
> 即便已经存在一个叫 main 的分支，它也会覆盖掉它。
> 如果你只是用了 git init，此时你处于默认分支（通常是 master），这行命令会直接把它改名为 main。
> main：这是你想要赋予分支的新名字。

### 3.2 添加忽略文件

至少忽略：

```gitignore
.idea/
.vscode/
node_modules/
dist/
.env
backend/.run/
*.log
coverage.out
```

### 3.3 建立分支习惯

推荐：

- `main`：稳定主分支
- `feature/account-auth`
- `feature/video-publish`
- `feature/feed-cache`

### 3.4 提交规范

推荐提交信息：

- `feat: add account register and login`
- `feat: add video publish flow`
- `fix: handle duplicate like request`
- `chore: add docker compose for local infra`

## 关联远程仓库

### 1. 关联远程仓库（将 `<URL>` 替换为你实际的仓库地址）

git remote add origin <你的远程仓库URL>

### 2. 验证是否关联成功

git remote -v


### 第二步：首次提交并推送 (main 分支)

你现在处于 `main` 分支，先完成初始化的代码提交：

1. **创建 .gitignore** （参考上一条回复，务必先做这一步）。
2. **暂存与提交** ：
   暂存 git add .

```
   git add .
   # 遵循 3.4 的规范，初始提交通常用 chore 或 feat
   git commit -m "chore: initial project structure"
```

1. **推送至远程** ：
   **Bash**

```
   # -u 参数会建立本地 main 与远程 main 的追踪关系，以后直接 git push 即可
   git push -u origin main
```



### 第二步：首次提交并推送 (main 分支)

你现在处于 `main` 分支，先完成初始化的代码提交：

1. **创建 .gitignore** （参考上一条回复，务必先做这一步）。
2. **暂存与提交** ：
   **Bash**

```
   git add .
   # 遵循 3.4 的规范，初始提交通常用 chore 或 feat
   git commit -m "chore: initial project structure"
```

1. **推送至远程** ：
   **Bash**

```
   # -u 参数会建立本地 main 与远程 main 的追踪关系，以后直接 git push 即可
   git push -u origin main
```
