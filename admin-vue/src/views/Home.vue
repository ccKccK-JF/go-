<template>
    <el-container class="home-container">
        <el-aside :width="isCollapse ? '64px' : '200px'">
            <div class="logo">
                <img :src="brandLogo" class="siderbar-logo">
                <h3 v-show="!isCollapse">通用后台管理系统</h3>
            </div>
            <el-menu background-color="transparent" text-color="rgba(255,255,255,0.86)" unique-opened router
                :default-active="$route.path" :collapse="isCollapse" :collapse-transition="false">
                <!--无子集菜单-->
                <el-menu-item :index="'/' + item.url" v-for="item in noChildren" :key="item.menuName"
                    @click="saveNavState('/' + item.url)">
                    <i :class="item.icon"></i>
                    <template slot="title">
                        <span>{{ item.menuName }}</span>
                    </template>
                </el-menu-item>
                <!--有子集菜单-->
                <el-submenu :index="item.id + ''" v-for="item in hasChildren" :key="item.id">
                    <template slot="title">
                        <i :class="item.icon"></i>
                        <span>{{ item.menuName }}</span>
                    </template>
                    <el-menu-item :index="'/' + subItem.url" v-for="subItem in item.menuSvoList" :key="subItem.id"
                        @click="saveNavState('/' + subItem.url)">
                        <template slot="title">
                            <i :class="subItem.icon"></i>
                            <span>{{ subItem.menuName }}</span>
                        </template>
                    </el-menu-item>
                </el-submenu>
            </el-menu>
        </el-aside>
        <el-container>
            <el-header>
                <div class="header-left">
                    <div class="fold-btn">
                        <i :class="collapseBtnClass" @click="toggleCollapse"></i>
                    </div>
                    <el-breadcrumb separator="/" v-if="$router.currentRoute.path != '/welcome'">
                        <el-breadcrumb-item :to="{ path: '/welcome' }">首页</el-breadcrumb-item>
                        <el-breadcrumb-item>{{ $route.meta.sTitle }}</el-breadcrumb-item>
                        <el-breadcrumb-item>{{ $route.meta.tTitle }}</el-breadcrumb-item>
                    </el-breadcrumb>
                    <el-breadcrumb separator="/" v-else>
                        <el-breadcrumb-item :to="{ path: '/welcome' }">首页</el-breadcrumb-item>
                    </el-breadcrumb>
                </div>
                <div class="header-right">
                    <HeadImage />
                </div>
            </el-header>
            <Tags />
            <el-main><router-view /></el-main>
        </el-container>
    </el-container>
</template>

<script>
import storage from '@/utils/storage'
import HeadImage from '@/components/HeadImage'
import Tags from '@/components/Tags'

export default {
    name: "Home",
    components: { HeadImage, Tags },
    data() {
        return {
            brandLogo:
                'https://coresg-normal.trae.ai/api/ide/v1/text_to_image?prompt=modern%20minimal%20admin%20dashboard%20logo%2C%20flat%20vector%20mark%2C%20rounded%20square%20app%20icon%2C%20geometric%20letter%20A%20monogram%2C%20blue%20to%20cyan%20gradient%2C%20subtle%20glass%20highlight%2C%20clean%20white%20background%2C%20high%20contrast%2C%20crisp%20edges%2C%20no%20text%2C%20no%20watermark%2C%20professional%20SaaS%20brand&image_size=square',
            leftMenuList: storage.getItem("leftMenuList"),
            activePath: '',
            collapseBtnClass: "el-icon-s-fold",
            isCollapse: false,

        }
    },
    computed: {
        // 无子集
        noChildren() {
            return this.leftMenuList.filter(item => !item.menuSvoList)
        },
        // 有子集
        hasChildren() {
            return this.leftMenuList.filter(item => item.menuSvoList)
        }
    },
    methods: {
        // 点击实现跳转
        saveNavState(activePath) {
            storage.setItem('activePath', activePath)
            this.activePath = activePath
        },
        // 张开和折叠
        toggleCollapse() {
            this.isCollapse = !this.isCollapse
            if (this.isCollapse) {
                this.collapseBtnClass = 'el-icon-s-unfold'
            } else {
                this.collapseBtnClass = 'el-icon-s-fold'
            }
        }
    }
}
</script>

<style lang="less" scoped>
.home-container {
    height: 100%;

    .el-aside {
        background: linear-gradient(180deg, #0f172a, #111827 55%, #0b1220);
        border-right: 1px solid rgba(255, 255, 255, 0.06);
        box-shadow: 22px 0 70px rgba(15, 23, 42, 0.22);
        position: relative;

        &:before {
            content: '';
            position: absolute;
            inset: 0;
            background: radial-gradient(900px 540px at 0% 0%, rgba(37, 99, 235, 0.28), rgba(255, 255, 255, 0) 60%),
                radial-gradient(700px 420px at 100% 20%, rgba(16, 185, 129, 0.16), rgba(255, 255, 255, 0) 60%);
            opacity: 0.9;
            pointer-events: none;
        }

        .logo {
            margin-top: 8px;
            display: flex;
            align-items: center;
            height: 54px;
            color: rgba(255, 255, 255, 0.92);
            font-weight: 800;
            letter-spacing: 0.3px;
            padding: 0 14px;
            position: relative;
            z-index: 1;

            .siderbar-logo {
                width: 34px;
                height: 34px;
                border-radius: 12px;
                margin-right: 12px;
                box-shadow: 0 16px 40px rgba(0, 0, 0, 0.25);
                border: 1px solid rgba(255, 255, 255, 0.12);
            }
        }

        .el-menu {
            border-right: none;
            padding: 8px 10px 12px;
            position: relative;
            z-index: 1;
        }

        /deep/ .el-menu-item,
        /deep/ .el-submenu__title {
            border-radius: 12px;
            height: 44px;
            line-height: 44px;
            margin: 6px 0;
        }

        /deep/ .el-submenu__title i,
        /deep/ .el-menu-item i {
            color: rgba(255, 255, 255, 0.78);
        }

        /deep/ .el-menu-item:hover,
        /deep/ .el-submenu__title:hover {
            background: rgba(59, 130, 246, 0.12) !important;
        }

        /deep/ .el-menu-item.is-active {
            background: rgba(37, 99, 235, 0.28) !important;
            color: #fff !important;
        }
    }

    .el-header {
        height: 56px !important;
        background: rgba(255, 255, 255, 0.78);
        border-bottom: 1px solid rgba(15, 23, 42, 0.06);
        backdrop-filter: blur(12px);
        display: flex;
        align-items: center;
        justify-content: space-between;

        .header-left {
            display: flex;
            align-items: center;
            gap: 12px;
            min-width: 0;
        }

        .header-right {
            display: flex;
            align-items: center;
        }

        .fold-btn {
            font-size: 23px;
            cursor: pointer;
            width: 40px;
            height: 40px;
            display: flex;
            align-items: center;
            justify-content: center;
            border-radius: 12px;
            color: rgba(15, 23, 42, 0.72);
            transition: background 0.15s ease, transform 0.15s ease;
        }

        .fold-btn:hover {
            background: rgba(15, 23, 42, 0.06);
            transform: translateY(-1px);
        }

        /deep/ .el-breadcrumb__inner {
            color: rgba(15, 23, 42, 0.72);
            font-weight: 700;
        }
    }

    .el-main {
        background: transparent;
        padding: 16px;
    }
}
</style>
