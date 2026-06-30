<template>
  <div class="my-page">
    <div class="user-header">
      <div class="avatar">
        <i class="el-icon-user-solid" />
      </div>
      <div class="user-info">
        <div class="user-name">{{ userName }}</div>
        <div class="user-subtitle">{{ token ? userEmail : '未登录账号' }}</div>
      </div>
    </div>

    <div class="menu-list" v-if="token">
      <div class="menu-item" @click="$router.push('/orders')">
        <i class="el-icon-document" />
        <span>历史订单</span>
        <i class="el-icon-arrow-right arrow" />
      </div>
      <div class="menu-item" @click="$router.push('/address')">
        <i class="el-icon-location" />
        <span>地址管理</span>
        <i class="el-icon-arrow-right arrow" />
      </div>
    </div>

    <div class="logout-section" v-if="token">
      <button class="btn-logout" @click="logout">退出登录</button>
    </div>
    <div class="login-section" v-else>
      <p class="login-tip">使用邮箱验证码登录后可查看订单和管理地址</p>
      <div class="login-form">
        <input v-model.trim="email" class="login-input" placeholder="请输入邮箱地址" />
        <div class="code-row">
          <input v-model.trim="code" class="login-input" placeholder="请输入6位验证码" maxlength="6" />
          <button class="btn-code" :disabled="sending || countdown > 0" @click="sendCode">
            {{ countdown > 0 ? `${countdown}s` : (sending ? '发送中' : '发送验证码') }}
          </button>
        </div>
      </div>
      <button class="btn-login" @click="handleLogin">邮箱登录</button>
    </div>
  </div>
</template>

<script>
import { sendLoginCode, userLogin } from '../api'

export default {
  name: 'My',
  data() {
    return {
      userName: '未登录',
      userEmail: '',
      email: '',
      code: '',
      sending: false,
      countdown: 0,
      timer: null
    }
  },
  computed: {
    token() { return this.$store.state.token }
  },
  created() {
    if (this.token) {
      this.userName = localStorage.getItem('userName') || '用户'
      this.userEmail = localStorage.getItem('userEmail') || ''
    }
  },
  beforeDestroy() {
    if (this.timer) clearInterval(this.timer)
  },
  methods: {
    async sendCode() {
      if (!this.email) {
        this.$message.warning('请输入邮箱地址')
        return
      }
      this.sending = true
      try {
        const res = await sendLoginCode(this.email)
        this.$message.success(res.data || '验证码已发送')
        this.startCountdown()
      } catch (e) {
      } finally {
        this.sending = false
      }
    },
    startCountdown() {
      this.countdown = 60
      if (this.timer) clearInterval(this.timer)
      this.timer = setInterval(() => {
        this.countdown -= 1
        if (this.countdown <= 0) {
          clearInterval(this.timer)
          this.timer = null
          this.countdown = 0
        }
      }, 1000)
    },
    async handleLogin() {
      if (!this.email) {
        this.$message.warning('请输入邮箱地址')
        return
      }
      if (!this.code || this.code.length !== 6) {
        this.$message.warning('请输入6位验证码')
        return
      }
      try {
        const res = await userLogin(this.email, this.code)
        if (res.data && res.data.token) {
          this.$store.commit('setToken', res.data.token)
          this.userName = res.data.name || '用户'
          this.userEmail = res.data.email || this.email
          localStorage.setItem('userName', this.userName)
          localStorage.setItem('userEmail', this.userEmail)
          this.$message.success('登录成功')
        }
      } catch (e) {}
    },
    logout() {
      this.$store.commit('setToken', '')
      localStorage.removeItem('userName')
      localStorage.removeItem('userEmail')
      this.userName = '未登录'
      this.userEmail = ''
      this.email = ''
      this.code = ''
      this.$message.success('已退出')
    }
  }
}
</script>

<style scoped lang="scss">
.my-page { min-height: 100vh; background: #f5f5f5; }
.user-header {
  background: linear-gradient(135deg, #ffc200, #ff9900);
  padding: 40px 20px 30px;
  display: flex;
  align-items: center;
  gap: 16px;
}
.avatar {
  width: 60px; height: 60px; border-radius: 50%;
  background: rgba(255,255,255,0.3);
  display: flex; align-items: center; justify-content: center;
  i { font-size: 32px; color: #fff; }
}
.user-name { color: #fff; font-size: 18px; font-weight: bold; }
.user-subtitle { margin-top: 6px; color: rgba(255,255,255,0.85); font-size: 13px; }
.menu-list { margin: 12px; background: #fff; border-radius: 8px; overflow: hidden; }
.menu-item {
  display: flex; align-items: center; padding: 16px;
  border-bottom: 1px solid #f5f5f5; cursor: pointer;
  i:first-child { font-size: 20px; color: #ffc200; margin-right: 12px; }
  span { flex: 1; font-size: 15px; }
  .arrow { color: #ccc; }
}
.logout-section, .login-section { padding: 20px; text-align: center; }
.login-form {
  background: #fff;
  border-radius: 12px;
  padding: 16px;
  margin-bottom: 16px;
}
.login-input {
  width: 100%;
  border: 1px solid #e5e5e5;
  border-radius: 10px;
  padding: 12px 14px;
  font-size: 14px;
  outline: none;
}
.code-row {
  display: flex;
  gap: 10px;
  margin-top: 12px;
  .login-input { flex: 1; }
}
.btn-code {
  min-width: 110px;
  border: none;
  border-radius: 10px;
  background: #fff4cc;
  color: #a66b00;
  font-size: 13px;
  cursor: pointer;
}
.btn-code:disabled { opacity: 0.7; cursor: not-allowed; }
.btn-logout {
  width: 100%; padding: 12px; background: #fff; border: 1px solid #ff5b3d;
  color: #ff5b3d; border-radius: 20px; font-size: 15px; cursor: pointer;
}
.btn-login {
  width: 100%; padding: 12px; background: #ffc200; border: none;
  color: #333; border-radius: 20px; font-size: 15px; font-weight: bold; cursor: pointer;
}
.login-tip { color: #999; font-size: 14px; margin-bottom: 12px; }
</style>
