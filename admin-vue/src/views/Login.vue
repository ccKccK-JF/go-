<template>
    <div class="login_container">
        <div class="login_box">
            <el-form class="login_form" ref="loginFormRef" :rules="rules" :model="loginForm">
                <div class="brand">
                    <img class="brand-logo" :src="brandLogo" alt="logo" />
                    <div class="brand-text">
                        <div class="title">通用后台管理系统</div>
                        <div class="sub">简洁高效 · 统一权限 · 现代体验</div>
                    </div>
                </div>
                <el-form-item prop="username">
                    <el-input placeholder="账号" prefix-icon="el-icon-user-solid" v-model="loginForm.username"
                        clearable autocomplete="on"></el-input>
                </el-form-item>
                <el-form-item prop="password">
                    <el-input placeholder="密码" prefix-icon="el-icon-key" v-model="loginForm.password" clearable
                        show-password type="password" autocomplete="on"></el-input>
                </el-form-item>
                <el-form-item prop="image">
                    <div class="captcha_row">
                        <el-input class="captcha_input" placeholder="验证码" prefix-icon="el-icon-view" maxlength="6"
                            v-model="loginForm.image" clearable />
                        <el-image class="captcha_img" :src="image" @click="getCaptcha" />
                    </div>
                </el-form-item>
                <el-form-item>
                    <el-row :gutter="20">
                        <el-col :span="12" :offset="0">
                            <el-button type="primary" class="btn" @click="loginBtn">登录</el-button>
                        </el-col>
                        <el-col :span="12" :offset="0">
                            <el-button type="info" class="btn" @click="resetLoginForm">重置</el-button>
                        </el-col>
                    </el-row>
                </el-form-item>
                <div class="footer">建议使用最新版 Chrome/Edge 浏览器</div>
            </el-form>
        </div>
    </div>
</template>

<script>
export default {
    name: "Login",
    data() {
        return {
            brandLogo:
                'https://coresg-normal.trae.ai/api/ide/v1/text_to_image?prompt=modern%20minimal%20admin%20dashboard%20logo%2C%20flat%20vector%20mark%2C%20rounded%20square%20app%20icon%2C%20geometric%20letter%20A%20monogram%2C%20blue%20to%20cyan%20gradient%2C%20subtle%20glass%20highlight%2C%20clean%20white%20background%2C%20high%20contrast%2C%20crisp%20edges%2C%20no%20text%2C%20no%20watermark%2C%20professional%20SaaS%20brand&image_size=square',
            image: '',
            rules: {
                username: [
                    {
                        required: true, message: "请输入账号", trigger: "blur"
                    }
                ],
                password: [
                    {
                        required: true, message: "请输入密码", trigger: "blur"
                    }
                ],
                image: [
                    {
                        required: true, message: "请输入验证码", trigger: "blur"
                    }
                ]
            },
            loginForm: {
                username: '',
                password: '',
                image: '',
                idKey: ''
            }
        }
    },
    methods: {
        // 获取验证码
        async getCaptcha() {
            const { data: res } = await this.$api.captcha()
            // console.log("获取验证码res数据：", res)
            if (res.code !== 200) {
                this.$message.error(res.message)
            } else {
                this.image = res.data.image
                this.loginForm.idKey = res.data.idKey
            }
        },
        // 登录
        loginBtn() {
            this.$refs.loginFormRef.validate(async valid => {
                if (valid) {
                    const { data: res } = await this.$api.login(this.loginForm)
                    // console.log("获取登录的res数据", res)
                    if (res.code !== 200) {
                        this.$message.error(res.message)
                    } else {
                        this.$message.success("登录成功")
                        this.$store.commit('saveSysAdmin', res.data.sysAdmin)
                        this.$store.commit('saveToken', res.data.token)
                        this.$store.commit('saveLeftMenuList', res.data.leftMenuList)
                        this.$store.commit('savePermissionList', res.data.permissionList)
                        await this.$router.push("/home")
                    }
                } else {
                    return false
                }
            })
        },
        // 重置
        resetLoginForm() {
            this.$refs.loginFormRef.resetFields()
        }
    },
    created() {
        this.getCaptcha()
    }
}
</script>

<style lang="less" scoped>
.login_container {
    height: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    position: relative;

    background: radial-gradient(1200px 600px at 16% 0%, rgba(37, 99, 235, 0.36), rgba(255, 255, 255, 0) 60%),
        radial-gradient(900px 520px at 88% 12%, rgba(16, 185, 129, 0.26), rgba(255, 255, 255, 0) 58%),
        radial-gradient(700px 420px at 50% 100%, rgba(99, 102, 241, 0.18), rgba(255, 255, 255, 0) 55%),
        #0b1220;

    &:before {
        content: "";
        position: absolute;
        inset: 0;
        background-image: url('https://coresg-normal.trae.ai/api/ide/v1/text_to_image?prompt=abstract%20gradient%20wave%20background%2C%20dark%20navy%20to%20blue%20to%20cyan%2C%20soft%20glow%2C%20subtle%20noise%2C%20modern%20SaaS%20landing%20background%2C%20no%20text%2C%20no%20logos%2C%20no%20watermark%2C%20high%20quality%2C%20smooth%20curves&image_size=landscape_16_9');
        background-size: cover;
        background-position: center;
        opacity: 0.42;
    }

    &:after {
        content: "";
        position: absolute;
        inset: 0;
        background: linear-gradient(135deg, rgba(15, 23, 42, 0.78), rgba(37, 99, 235, 0.12));
    }

    .login_box {
        width: 420px;
        background: rgba(255, 255, 255, 0.82);
        border: 1px solid rgba(255, 255, 255, 0.55);
        border-radius: 18px;
        box-shadow: 0 26px 80px rgba(15, 23, 42, 0.35);
        backdrop-filter: blur(14px);
        position: relative;
        z-index: 2;

        .login_form {
            padding: 22px 22px 18px;
            box-sizing: border-box;

            .brand {
                display: flex;
                align-items: center;
                gap: 14px;
                margin-bottom: 18px;
            }

            .brand-logo {
                width: 44px;
                height: 44px;
                border-radius: 14px;
                box-shadow: 0 12px 26px rgba(15, 23, 42, 0.18);
                border: 1px solid rgba(15, 23, 42, 0.08);
            }

            .brand-text {
                flex: 1;
            }

            .title {
                font-size: 20px;
                line-height: 1.2;
                font-weight: 800;
                letter-spacing: 0.4px;
                color: rgba(15, 23, 42, 0.92);
            }

            .sub {
                margin-top: 6px;
                font-size: 13px;
                color: rgba(15, 23, 42, 0.6);
            }

            .captcha_row {
                display: flex;
                align-items: center;
                gap: 10px;
            }

            .captcha_input {
                flex: 1;
            }

            .captcha_img {
                width: 140px;
                height: 38px;
                border-radius: 12px;
                border: 1px solid rgba(15, 23, 42, 0.12);
                cursor: pointer;
                transition: transform 0.18s ease, box-shadow 0.18s ease;
            }

            .captcha_img:hover {
                transform: translateY(-1px);
                box-shadow: 0 14px 28px rgba(15, 23, 42, 0.18);
            }

            .btn {
                width: 100%;
                font-size: 16px;
                height: 40px;
            }

            .footer {
                margin-top: 6px;
                text-align: center;
                font-size: 12px;
                color: rgba(15, 23, 42, 0.55);
            }
        }
    }
}
</style>
