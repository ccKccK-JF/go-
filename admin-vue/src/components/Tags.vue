<template>
    <div class="tags">
        <el-tag class="tag" size="medium" closable :effect="item.title == $route.meta.tTitle ? 'dark' : 'plain'"
            v-for="item, index in tags" :key="item.path" @click="goTo(item.path)" @close="close(index)"
            :closable="index > 0" :disable-transitions="true">
            <i class="circular" v-show="item.title == $route.meta.tTitle"></i>
            {{ item.title }}</el-tag>
    </div>
</template>

<script>
export default {
    name: "Tags",
    data() {
        return {
            tags: [{
                title: "首页",
                path: "/welcome"
            }]
        }
    },
    watch: {
        $route: {
            immediate: true,
            handler(val) {
                const boolean = this.tags.find(item => {
                    return val.path == item.path
                })
                if (!boolean) {
                    this.tags.push({
                        title: val.meta.tTitle,
                        path: val.path
                    })
                }
            }
        }
    },
    methods: {
        // 点击跳转到指定位置
        goTo(path) {
            this.$router.push(path)
        },
        // 点击关闭
        close(i) {
            if (this.tags[i].path == this.$route.meta.path && i !== this.tags.length - 1) {
                this.$router.push(this.tags[this.tags.length - 1].path)
            } else if (i === this.tags.length - 1) {
                this.$router.push(this.tags[this.tags.length - 2].path)
            }
            this.tags.splice(i, 1)
        }
    }
}
</script>

<style lang="less" scoped>
.tags {
    padding: 10px 14px;
    display: flex;
    align-items: center;
    gap: 8px;
    overflow-x: auto;
    overflow-y: hidden;
    background: rgba(255, 255, 255, 0.8);
    border-top: 1px solid rgba(15, 23, 42, 0.06);
    border-bottom: 1px solid rgba(15, 23, 42, 0.06);
    backdrop-filter: blur(10px);

    .tag {
        cursor: pointer;
        border-radius: 999px;
        border: 1px solid rgba(15, 23, 42, 0.08);
        padding: 0 10px;
        height: 30px;
        line-height: 28px;
        font-weight: 700;
        color: rgba(15, 23, 42, 0.78);
        background: rgba(255, 255, 255, 0.7);
        box-shadow: 0 10px 20px rgba(15, 23, 42, 0.06);
        transition: transform 0.15s ease, box-shadow 0.15s ease, background 0.15s ease;

        .circular {
            width: 8px;
            height: 8px;
            margin-right: 4px;
            background-color: #fff;
            border-radius: 50%;
            display: inline-block;
        }
    }

    .tag:hover {
        transform: translateY(-1px);
        box-shadow: 0 16px 32px rgba(15, 23, 42, 0.10);
    }
}
</style>
