# FeedSystem 新人渐进式文档组

这套文档不是对 `feedsystem_cankao` 的逐文件翻译，而是把它重组为一条适合新同事从零学习和亲手搭建的路径。

目标有三个：

1. 从零搭好开发环境，理解 Git、Docker、数据库、缓存、消息队列、前后端联调的基本方法。
2. 按“可运行的微小里程碑”逐步实现一个短视频 Feed 系统，每一步都能跑、能测、能解释。
3. 在学习参考项目的同时，吸收它值得借鉴的设计，并把工程化短板一起升级掉，最终能独立搭一个更稳、更清晰、更容易维护的新项目。

推荐阅读顺序：

1. [00-学习总览.md](f:\my_F\study\project\feedsystem\feedsystem_new\00-学习总览.md)
2. [01-从零准备环境.md](f:\my_F\study\project\feedsystem\feedsystem_new\01-从零准备环境.md)
3. [02-里程碑1-账号与认证.md](f:\my_F\study\project\feedsystem\feedsystem_new\02-里程碑1-账号与认证.md)
4. [03-里程碑2-视频发布与详情.md](f:\my_F\study\project\feedsystem\feedsystem_new\03-里程碑2-视频发布与详情.md)
5. [04-里程碑3-点赞评论与同步一致性.md](f:\my_F\study\project\feedsystem\feedsystem_new\04-里程碑3-点赞评论与同步一致性.md)
6. [05-里程碑4-Feed流与缓存.md](f:\my_F\study\project\feedsystem\feedsystem_new\05-里程碑4-Feed流与缓存.md)
7. [06-里程碑5-关注流-异步化与分布式思维.md](f:\my_F\study\project\feedsystem\feedsystem_new\06-里程碑5-关注流-异步化与分布式思维.md)
8. [07-测试-部署-观测-工程化升级.md](f:\my_F\study\project\feedsystem\feedsystem_new\07-测试-部署-观测-工程化升级.md)
9. [08-参考项目复盘与改进清单.md](f:\my_F\study\project\feedsystem\feedsystem_new\08-参考项目复盘与改进清单.md)

使用建议：

- 每完成一个里程碑，再进入下一个。
- 每个里程碑都至少完成一次“启动服务 -> 调接口 -> 看数据库/缓存/队列变化 -> 写测试 -> 提交 Git”。
- 不要只追求把功能做出来，要同时回答三个问题：
  - 用户做了什么动作？
  - 系统需要经过哪些模块？
  - 为什么这样设计比“全堆在一个接口里”更合理？

