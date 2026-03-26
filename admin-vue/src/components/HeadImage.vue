<template>
    <div class="user">
        <div class="user-name">{{ sysAdmin.username }}</div>
        <el-dropdown>
            <img v-if="!sysAdmin.icon" :src="avatarFallback" class="user-avator" />
            <img v-else :src="sysAdmin.icon" class="user-avator" />
            <el-dropdown-menu>
                <el-dropdown-item>
                    <span @click="openPersonal">个人信息</span>
                </el-dropdown-item>
                <el-dropdown-item>
                    <span @click="logout">退出登录</span>
                </el-dropdown-item>
            </el-dropdown-menu>
        </el-dropdown>
    </div>
</template>

<script>
import storage from '@/utils/storage'

export default {
    name: "HeadImage",
    data() {
        return {
            sysAdmin: storage.getItem("sysAdmin"),
            avatarFallback:
                'https://coresg-normal.trae.ai/api/ide/v1/text_to_image?prompt=modern%20minimal%20avatar%20icon%2C%20soft%203D%20clay%20style%2C%20rounded%20square%20background%2C%20blue%20gradient%2C%20simple%20user%20silhouette%2C%20subtle%20shadow%2C%20no%20text%2C%20no%20watermark%2C%20high%20quality&image_size=square'
        }
    },
    methods: {
        // 跳转个人信息页面
        openPersonal() {
            this.$router.push("/personal")
        },
        // 退出登录
        async logout() {
            const confirmResult = await this.$confirm('确定要退出登录吗, 是否继续?', '提示', {
                confirmButtonText: '确定',
                cancelButtonText: '取消',
                type: 'warning'
            }).catch(err => err)
            if (confirmResult !== 'confirm') {
                return this.$message.info('已取消删除')
            }
            this.$storage.clearAll()
            this.$router.push('/login')
            this.$message.success('退出成功')
        }
    }
}
</script>

<style lang="less" scoped>
.user {
    display: flex;
    align-items: center;
    gap: 12px;
}

.user-name {
    font-size: 14px;
    font-weight: 700;
    color: rgba(15, 23, 42, 0.78);
}

.user-avator {
    cursor: pointer;
    width: 40px;
    height: 40px;
    border-radius: 10px;
    border: 1px solid rgba(15, 23, 42, 0.08);
    box-shadow: 0 10px 24px rgba(15, 23, 42, 0.12);
    transition: transform 0.18s ease, box-shadow 0.18s ease;
}

.user-avator:hover {
    transform: translateY(-1px);
    box-shadow: 0 16px 34px rgba(15, 23, 42, 0.16);
}
</style>
