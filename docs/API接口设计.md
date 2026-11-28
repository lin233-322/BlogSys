请求方法        url                             作用                    权限

users表
post            /api/v1/auth/register           注册                    公开
post            /api/v1/auth/login              登录                    公开
get             /ap/v1/users?username=...       搜索用户                登录，限制返回公开资料
get             /api/v1/users/me                个人信息                登录
patch           /api/v1/users/me                修改个人信息            登录



posts表
get             /api/v1/posts                   分页获取帖子            公开
get             /api/v1/posts/:postId           查询帖子                公开
post            /api/v1/posts/                  创建帖子                登录
patch           /api/v1/posts/:postId           修改帖子                作者/管理员
delete          /api/v1/posts/:postId           删除帖子                作者/管理员

catwgories表
get             /api/v1/categories/:categoryId  获取分类详情            公开
post            /api/v1/categories              创建分类                管理员
patch           /api/v1/categories/:categoryId  修改分类                管理员
delete          /api/v1/categories/:categoryId  删除分类                管理员

tags表
get             /api/v1/tags                    获取标签列表            公开
get             /api/v1/tags/:tagsId            获取标签详情            公开
post            /api/v1/tags                    创建标签                管理员
patch           /api/v1/tags/:tagsId            修改标签                管理员
delete          /api/v1/tags/:tagsId            删除标签                管理员

comments表
get             /api/v1/posts/:postId/comments  获取帖子评论            公开
post            /api/v1/posts/:postId/comments  发布评论                登录
delete          /api/v1/comments/:commentsId    删除评论                作者/管理员
patch           /api/v1/comments/:commentId/status 管理状态             管理员
