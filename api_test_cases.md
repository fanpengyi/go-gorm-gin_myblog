# 接口测试用例与结果

## 1. 用户注册接口

- **请求**
    - 方法：POST
    - URL：http://localhost:8080/register
    - Body（JSON）：
      ```json
      {
        "username": "testuser",
        "password": "123456",
        "email": "testuser@example.com"
      }
      ```

- **预期结果**
    - 状态码：200
    - 响应体：
      ```json
      {
        "msg": "注册成功"
      }
      ```

- **异常用例：用户名或邮箱已存在**
    - 状态码：400
    - 响应体：
      ```json
      {
        "error": "用户名或邮箱已存在"
      }
      ```

---

## 2. 用户登录接口

- **请求**
    - 方法：POST
    - URL：http://localhost:8080/login
    - Body（JSON）：
      ```json
      {
        "username": "testuser",
        "password": "123456"
      }
      ```

- **预期结果**
    - 状态码：200
    - 响应体：
      ```json
      {
        "token": "<JWT令牌>"
      }
      ```

- **异常用例：密码错误**
    - 状态码：401
    - 响应体：
      ```json
      {
        "error": "密码错误"
      }
      ```

- **异常用例：用户不存在**
    - 状态码：401
    - 响应体：
      ```json
      {
        "error": "用户不存在"
      }
      ```

---

## 3. 认证中间件接口

- **请求**
    - 方法：GET
    - URL：http://localhost:8080/protected
    - Header：Authorization: <JWT令牌>

- **预期结果**
    - 状态码：200
    - 响应体：根据业务返回内容

- **异常用例：token无效或缺失**
    - 状态码：401
    - 响应体：
      ```json
      {
        "error": "token无效"
      }
      ```

---

## 4. 创建文章接口

- **请求**
    - 方法：POST
    - URL：http://localhost:8080/posts
    - Header：Authorization: <JWT令牌>
    - Body（JSON）：
      ```json
      {
        "title": "Go语言入门",
        "content": "Go语言是一门很棒的编程语言。"
      }
      ```

- **预期结果**
    - 状态码：200
    - 响应体：
      ```json
      {
        "msg": "创建成功",
        "postfunc": {
          "ID": 1,
          "Title": "Go语言入门",
          "Content": "Go语言是一门很棒的编程语言。",
          "UserID": 1
        }
      }
      ```

- **异常用例：未认证用户**
    - 状态码：401
    - 响应体：
      ```json
      {
        "error": "用户不存在"
      }
      ```

---

## 5. 获取所有文章接口

- **请求**
    - 方法：GET
    - URL：http://localhost:8080/posts

- **预期结果**
    - 状态码：200
    - 响应体：
      ```json
      {
        "posts": [
          {
            "ID": 1,
            "Title": "Go语言入门",
            "Content": "Go语言是一门很棒的编程语言。",
            "User": { "ID": 1, "Username": "testuser" }
          }
        ]
      }
      ```

---

## 6. 获取单个文章详情接口

- **请求**
    - 方法：GET
    - URL：http://localhost:8080/posts/1

- **预期结果**
    - 状态码：200
    - 响应体：
      ```json
      {
        "postfunc": {
          "ID": 1,
          "Title": "Go语言入门",
          "Content": "Go语言是一门很棒的编程语言。",
          "User": { "ID": 1, "Username": "testuser" }
        }
      }
      ```

- **异常用例：文章不存在**
    - 状态码：404
    - 响应体：
      ```json
      {
        "error": "文章不存在"
      }
      ```

---

## 7. 创建评论接口

- **请求**
    - 方法：POST
    - URL：http://localhost:8080/comments
    - Header：Authorization: <JWT令牌>
    - Body（JSON）：
      ```json
      {
        "post_id": 1,
        "content": "写得很好，受益匪浅！"
      }
      ```

- **预期结果**
    - 状态码：200
    - 响应体：
      ```json
      {
        "msg": "评论成功",
        "comment": {
          "ID": 1,
          "Content": "写得很好，受益匪浅！",
          "User": { "ID": 1, "Username": "testuser" },
          "Post": { "ID": 1, "Title": "Go语言入门" }
        }
      }
      ```

- **异常用例：文章不存在**
    - 状态码：404
    - 响应体：
      ```json
      {
        "error": "文章不存在"
      }
      ```

---

## 8. 获取某篇文章的评论列表接口

- **请求**
    - 方法：GET
    - URL：http://localhost:8080/comments?post_id=1

- **预期结果**
    - 状态码：200
    - 响应体：
      ```json
      {
        "comments": [
          {
            "ID": 1,
            "Content": "写得很好，受益匪浅！",
            "User": { "ID": 1, "Username": "testuser" }
          }
        ],
        "total": 1
      }
      ```

- **异常用例：文章不存在**
    - 状态码：404
    - 响应体：
      ```json
      {
        "error": "文章不存在"
      }
      ```

---