-- ============================================================
-- 天机学堂 MySQL 建表SQL（从Java实体类提取）
-- ============================================================

-- ============================================================
-- 1. 用户模块 (tj_user)
-- ============================================================
CREATE DATABASE IF NOT EXISTS `tj_user` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;
USE `tj_user`;

-- 学员用户表
CREATE TABLE `user` (
    `id`          BIGINT       NOT NULL COMMENT '主键',
    `username`    VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '用户名',
    `cell_phone`  VARCHAR(20)  NOT NULL DEFAULT '' COMMENT '手机号',
    `password`    VARCHAR(128) NOT NULL DEFAULT '' COMMENT '密码',
    `status`      TINYINT      NOT NULL DEFAULT 1 COMMENT '账户状态：0-禁用，1-正常',
    `type`        TINYINT      NOT NULL DEFAULT 2 COMMENT '用户类型：1-其他员工, 2-普通学员，3-老师',
    `create_time` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `creater`     BIGINT       NOT NULL DEFAULT 0 COMMENT '创建者id',
    `updater`     BIGINT       NOT NULL DEFAULT 0 COMMENT '修改者id',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='学员用户表';

-- 教师详情表
CREATE TABLE `user_detail` (
    `id`          BIGINT       NOT NULL COMMENT '关联用户id',
    `type`        TINYINT      NOT NULL DEFAULT 0 COMMENT '用户类型：1-员工, 2-普通学员，3-老师',
    `name`        VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '名字',
    `gender`      TINYINT      NOT NULL DEFAULT 0 COMMENT '性别：0-男性，1-女性',
    `icon`        VARCHAR(255) NOT NULL DEFAULT '' COMMENT '头像地址',
    `email`       VARCHAR(128) NOT NULL DEFAULT '' COMMENT '邮箱',
    `qq`          VARCHAR(20)  NOT NULL DEFAULT '' COMMENT 'QQ号码',
    `birthday`    DATE                  DEFAULT NULL COMMENT '生日',
    `job`         VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '岗位',
    `province`    VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '省',
    `city`        VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '市',
    `district`    VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '区',
    `intro`       VARCHAR(500) NOT NULL DEFAULT '' COMMENT '个人介绍',
    `photo`       VARCHAR(255) NOT NULL DEFAULT '' COMMENT '形象照地址',
    `role_id`     BIGINT                DEFAULT NULL COMMENT '角色id',
    `create_time` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `creater`     BIGINT       NOT NULL DEFAULT 0 COMMENT '创建者id',
    `updater`     BIGINT       NOT NULL DEFAULT 0 COMMENT '更新者id',
    `dep_id`      BIGINT                DEFAULT NULL COMMENT '部门id',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='教师详情表';


-- ============================================================
-- 2. 认证模块 (tj_auth)
-- ============================================================
CREATE DATABASE IF NOT EXISTS `tj_auth` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;
USE `tj_auth`;

-- 账户、角色关联表
CREATE TABLE `account_role` (
    `id`         BIGINT NOT NULL AUTO_INCREMENT COMMENT '主键',
    `account_id` BIGINT NOT NULL COMMENT '账户id',
    `role_id`    BIGINT NOT NULL COMMENT '角色id',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='账户、角色关联表';

-- 登录信息记录表
CREATE TABLE `login_record` (
    `id`          BIGINT       NOT NULL AUTO_INCREMENT COMMENT '主键',
    `user_id`     BIGINT       NOT NULL COMMENT '用户id',
    `cell_phone`  VARCHAR(20)  NOT NULL DEFAULT '' COMMENT '手机号',
    `login_time`  DATETIME              DEFAULT NULL COMMENT '登录时间',
    `logout_time` DATETIME              DEFAULT NULL COMMENT '登出时间',
    `login_date`  DATE                  DEFAULT NULL COMMENT '登录日期',
    `duration`    BIGINT                DEFAULT 0 COMMENT '登录时长，单位是秒',
    `ipv4`        VARCHAR(50)  NOT NULL DEFAULT '' COMMENT 'ip地址',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='登录信息记录表';

-- 权限表（菜单）
CREATE TABLE `menu` (
    `id`          BIGINT       NOT NULL COMMENT '主键',
    `parent_id`   BIGINT       NOT NULL DEFAULT 0 COMMENT '父菜单id，默认0代表没有父菜单',
    `has_children` TINYINT(1)  NOT NULL DEFAULT 0 COMMENT '是否有子菜单，默认false',
    `label`       VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '菜单文本',
    `path`        VARCHAR(255) NOT NULL DEFAULT '' COMMENT '菜单路径',
    `icon`        VARCHAR(100) NOT NULL DEFAULT '' COMMENT '菜单图标',
    `priority`    INT          NOT NULL DEFAULT 127 COMMENT '顺序优先级，默认127',
    `create_time` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `creater`     BIGINT       NOT NULL DEFAULT 0 COMMENT '创建者id',
    `updater`     BIGINT       NOT NULL DEFAULT 0 COMMENT '更新者id',
    `dep_id`      BIGINT                DEFAULT NULL COMMENT '部门id',
    `deleted`     TINYINT      NOT NULL DEFAULT 0 COMMENT '逻辑删除，默认0',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='权限表，包括菜单权限和访问路径权限';

-- 权限表（API权限）
CREATE TABLE `privilege` (
    `id`          BIGINT       NOT NULL COMMENT '主键',
    `menu_id`     BIGINT       NOT NULL COMMENT '菜单id',
    `intro`       VARCHAR(255) NOT NULL DEFAULT '' COMMENT '说明',
    `method`      VARCHAR(10)  NOT NULL DEFAULT '' COMMENT 'API权限的请求方式',
    `uri`         VARCHAR(255) NOT NULL DEFAULT '' COMMENT 'API权限的请求路径',
    `internal`    TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '是否是内部接口',
    `create_time` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `creater`     BIGINT       NOT NULL DEFAULT 0 COMMENT '创建者id',
    `updater`     BIGINT       NOT NULL DEFAULT 0 COMMENT '更新者id',
    `dep_id`      BIGINT                DEFAULT NULL COMMENT '部门id',
    `deleted`     TINYINT      NOT NULL DEFAULT 0 COMMENT '逻辑删除，默认0',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='权限表，包括菜单权限和访问路径权限';

-- 角色表
CREATE TABLE `role` (
    `id`          BIGINT       NOT NULL COMMENT '主键',
    `code`        VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '角色代号，例如：admin',
    `name`        VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '角色名称',
    `type`        TINYINT      NOT NULL DEFAULT 0 COMMENT '角色类型：0-固定角色（不可选）1-自定义角色',
    `create_time` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `creater`     BIGINT       NOT NULL DEFAULT 0 COMMENT '创建者id',
    `updater`     BIGINT       NOT NULL DEFAULT 0 COMMENT '更新者id',
    `dep_id`      BIGINT                DEFAULT NULL COMMENT '部门id',
    `deleted`     TINYINT      NOT NULL DEFAULT 0 COMMENT '逻辑删除，默认0',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='角色表';

-- 角色菜单关联表
CREATE TABLE `role_menu` (
    `id`      BIGINT NOT NULL AUTO_INCREMENT COMMENT '主键',
    `role_id` BIGINT NOT NULL COMMENT '角色id',
    `menu_id` BIGINT NOT NULL COMMENT '菜单id',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='角色菜单关联表';

-- 角色权限关联表
CREATE TABLE `role_privilege` (
    `id`           BIGINT NOT NULL AUTO_INCREMENT COMMENT '主键',
    `role_id`      BIGINT NOT NULL COMMENT '角色id',
    `privilege_id` BIGINT NOT NULL COMMENT '权限id',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='角色权限关联表';


-- ============================================================
-- 3. 课程模块 (tj_course)
-- ============================================================
CREATE DATABASE IF NOT EXISTS `tj_course` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;
USE `tj_course`;

-- 草稿课程表
CREATE TABLE `course` (
    `id`                   BIGINT       NOT NULL COMMENT '课程草稿id',
    `name`                 VARCHAR(128) NOT NULL DEFAULT '' COMMENT '课程名称',
    `course_type`          TINYINT      NOT NULL DEFAULT 0 COMMENT '课程类型，1：直播课，2：录播课',
    `cover_url`            VARCHAR(255) NOT NULL DEFAULT '' COMMENT '封面链接',
    `first_cate_id`        BIGINT                DEFAULT NULL COMMENT '一级课程分类id',
    `second_cate_id`       BIGINT                DEFAULT NULL COMMENT '二级课程分类id',
    `third_cate_id`        BIGINT                DEFAULT NULL COMMENT '三级课程分类id',
    `free`                 TINYINT      NOT NULL DEFAULT 0 COMMENT '售卖方式0付费，1：免费',
    `price`                INT          NOT NULL DEFAULT 0 COMMENT '课程价格，单位为分',
    `template_type`        TINYINT      NOT NULL DEFAULT 1 COMMENT '模板类型，1：固定模板，2：自定义模板',
    `template_url`         VARCHAR(255) NOT NULL DEFAULT '' COMMENT '自定义模板的连接',
    `status`               TINYINT      NOT NULL DEFAULT 1 COMMENT '课程状态，1：待上架，2：已上架，3：下架，4：已完结',
    `purchase_start_time`  DATETIME              DEFAULT NULL COMMENT '课程购买有效期开始时间',
    `purchase_end_time`    DATETIME              DEFAULT NULL COMMENT '课程购买有效期结束时间',
    `step`                 TINYINT      NOT NULL DEFAULT 0 COMMENT '信息填写进度',
    `score`                INT          NOT NULL DEFAULT 0 COMMENT '课程评价得分，45代表4.5星',
    `media_duration`       INT          NOT NULL DEFAULT 0 COMMENT '课程总时长',
    `valid_duration`       INT          NOT NULL DEFAULT 0 COMMENT '课程有效期，单位月',
    `section_num`          INT          NOT NULL DEFAULT 0 COMMENT '课程总节数，包括练习',
    `dep_id`               BIGINT                DEFAULT NULL COMMENT '部门id',
    `publish_times`        INT          NOT NULL DEFAULT 0 COMMENT '发布次数',
    `publish_time`         DATETIME              DEFAULT NULL COMMENT '最近一次发布时间',
    `create_time`          DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time`          DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `creater`              BIGINT       NOT NULL DEFAULT 0 COMMENT '创建人',
    `updater`              BIGINT       NOT NULL DEFAULT 0 COMMENT '更新人',
    `deleted`              TINYINT      NOT NULL DEFAULT 0 COMMENT '逻辑删除',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='草稿课程表';

-- 课程目录表
CREATE TABLE `course_catalogue` (
    `id`                  BIGINT       NOT NULL COMMENT '课程目录id',
    `name`                VARCHAR(128) NOT NULL DEFAULT '' COMMENT '目录名称',
    `trailer`             TINYINT      NOT NULL DEFAULT 0 COMMENT '是否支持试看',
    `course_id`           BIGINT       NOT NULL COMMENT '课程id',
    `type`                TINYINT      NOT NULL DEFAULT 0 COMMENT '目录类型1：章，2：节，3：测试',
    `parent_catalogue_id` BIGINT       NOT NULL DEFAULT 0 COMMENT '所属章id',
    `media_id`            BIGINT                DEFAULT NULL COMMENT '媒资id',
    `video_id`            BIGINT                DEFAULT NULL COMMENT '视频id',
    `video_name`          VARCHAR(128) NOT NULL DEFAULT '' COMMENT '视频名称',
    `living_start_time`   DATETIME              DEFAULT NULL COMMENT '直播开始时间',
    `living_end_time`     DATETIME              DEFAULT NULL COMMENT '直播结束时间',
    `play_back`           TINYINT      NOT NULL DEFAULT 0 COMMENT '是否支持回放',
    `media_duration`      INT          NOT NULL DEFAULT 0 COMMENT '视频时长，以秒为单位',
    `c_index`             INT          NOT NULL DEFAULT 0 COMMENT '用于章节排序',
    `dep_id`              BIGINT                DEFAULT NULL COMMENT '部门id',
    `create_time`         DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time`         DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `creater`             BIGINT       NOT NULL DEFAULT 0 COMMENT '创建人',
    `updater`             BIGINT       NOT NULL DEFAULT 0 COMMENT '更新人',
    `deleted`             TINYINT      NOT NULL DEFAULT 0 COMMENT '逻辑删除',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='课程目录表';

-- 课程内容表
CREATE TABLE `course_content` (
    `id`               BIGINT   NOT NULL COMMENT '课程内容id',
    `course_introduce` TEXT              COMMENT '课程介绍',
    `use_people`       TEXT              COMMENT '适用人群',
    `course_detail`    TEXT              COMMENT '课程详情',
    `dep_id`           BIGINT            DEFAULT NULL COMMENT '部门id',
    `create_time`      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time`      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `creater`          BIGINT   NOT NULL DEFAULT 0 COMMENT '创建人',
    `updater`          BIGINT   NOT NULL DEFAULT 0 COMMENT '更新人',
    `deleted`          TINYINT  NOT NULL DEFAULT 0 COMMENT '逻辑删除',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='课程内容表';

-- 课程题目关系表
CREATE TABLE `course_subject` (
    `id`         BIGINT NOT NULL AUTO_INCREMENT COMMENT '课程题目关系id',
    `course_id`  BIGINT NOT NULL COMMENT '课程id',
    `subject_id` BIGINT NOT NULL COMMENT '题目id',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='课程题目关系表';

-- 课程老师关系表
CREATE TABLE `course_teacher` (
    `id`          BIGINT   NOT NULL COMMENT '课程老师关系id',
    `course_id`   BIGINT   NOT NULL COMMENT '课程id',
    `teacher_id`  BIGINT   NOT NULL COMMENT '老师id',
    `is_show`     TINYINT  NOT NULL DEFAULT 1 COMMENT '用户端是否展示',
    `c_index`     INT      NOT NULL DEFAULT 0 COMMENT '序号',
    `dep_id`      BIGINT            DEFAULT NULL COMMENT '部门id',
    `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `creater`     BIGINT   NOT NULL DEFAULT 0 COMMENT '创建人',
    `updater`     BIGINT   NOT NULL DEFAULT 0 COMMENT '更新人',
    `deleted`     TINYINT  NOT NULL DEFAULT 0 COMMENT '逻辑删除',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='课程老师关系表';

-- 课程分类表
CREATE TABLE `category` (
    `id`          BIGINT       NOT NULL AUTO_INCREMENT COMMENT '课程分类id',
    `name`        VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '分类名称',
    `parent_id`   BIGINT       NOT NULL DEFAULT 0 COMMENT '父分类id，一级分类父id为0',
    `level`       TINYINT      NOT NULL DEFAULT 0 COMMENT '分类级别，1,2,3',
    `priority`    INT          NOT NULL DEFAULT 0 COMMENT '同级目录优先级',
    `status`      TINYINT      NOT NULL DEFAULT 1 COMMENT '课程分类状态，1：正常，0：禁用',
    `create_time` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `creater`     BIGINT       NOT NULL DEFAULT 0 COMMENT '创建者',
    `updater`     BIGINT       NOT NULL DEFAULT 0 COMMENT '更新者',
    `deleted`     TINYINT      NOT NULL DEFAULT 0 COMMENT '逻辑删除',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='课程分类表';

-- 题目表（课程模块）
CREATE TABLE `subject` (
    `id`            BIGINT       NOT NULL AUTO_INCREMENT COMMENT '题目id',
    `name`          TEXT         NOT NULL COMMENT '题干',
    `subject_type`  TINYINT      NOT NULL DEFAULT 0 COMMENT '题目类型，1：单选题，2：多选题，3：不定向选择题，4：判断题，5：主观题',
    `difficulty`    TINYINT      NOT NULL DEFAULT 0 COMMENT '难易度，1：简单，2：中等，3：困难',
    `option1`       VARCHAR(500) NOT NULL DEFAULT '' COMMENT '选择题答案1',
    `option2`       VARCHAR(500) NOT NULL DEFAULT '' COMMENT '选择题答案2',
    `option3`       VARCHAR(500) NOT NULL DEFAULT '' COMMENT '选择题答案3',
    `option4`       VARCHAR(500) NOT NULL DEFAULT '' COMMENT '选择题答案4',
    `option5`       VARCHAR(500) NOT NULL DEFAULT '' COMMENT '选择题答案5',
    `option6`       VARCHAR(500) NOT NULL DEFAULT '' COMMENT '选择题答案6',
    `option7`       VARCHAR(500) NOT NULL DEFAULT '' COMMENT '选择题答案7',
    `option8`       VARCHAR(500) NOT NULL DEFAULT '' COMMENT '选择题答案8',
    `option9`       VARCHAR(500) NOT NULL DEFAULT '' COMMENT '选择题答案9',
    `option10`      VARCHAR(500) NOT NULL DEFAULT '' COMMENT '选择题答案10',
    `answer`        VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '选择题正确答案',
    `analysis`      TEXT                  COMMENT '答案解析',
    `correct_times` INT          NOT NULL DEFAULT 0 COMMENT '回答正确次数',
    `score`         INT          NOT NULL DEFAULT 0 COMMENT '分值',
    `dep_id`        BIGINT                DEFAULT NULL COMMENT '部门id',
    `create_time`   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time`   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `use_times`     INT          NOT NULL DEFAULT 0 COMMENT '引用次数',
    `answer_times`  INT          NOT NULL DEFAULT 0 COMMENT '作答次数',
    `creater`       BIGINT       NOT NULL DEFAULT 0 COMMENT '创建人',
    `updater`       BIGINT       NOT NULL DEFAULT 0 COMMENT '更新人',
    `deleted`       TINYINT      NOT NULL DEFAULT 0 COMMENT '逻辑删除',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='题目表';


-- ============================================================
-- 4. 交易模块 (tj_trade)
-- ============================================================
CREATE DATABASE IF NOT EXISTS `tj_trade` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;
USE `tj_trade`;

-- 购物车条目信息表
CREATE TABLE `cart` (
    `id`          BIGINT       NOT NULL COMMENT '购物车条目id',
    `user_id`     BIGINT       NOT NULL COMMENT '用户id',
    `course_id`   BIGINT       NOT NULL COMMENT '课程id',
    `cover_url`   VARCHAR(255) NOT NULL DEFAULT '' COMMENT '课程封面路径',
    `course_name` VARCHAR(128) NOT NULL DEFAULT '' COMMENT '课程名称',
    `price`       INT          NOT NULL DEFAULT 0 COMMENT '单价',
    `create_time` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='购物车条目信息表';

-- 订单表
CREATE TABLE `order` (
    `id`              BIGINT       NOT NULL COMMENT '订单id',
    `pay_order_no`    BIGINT                DEFAULT NULL COMMENT '支付交易流水单',
    `user_id`         BIGINT       NOT NULL COMMENT '用户id',
    `status`          TINYINT      NOT NULL DEFAULT 1 COMMENT '订单状态，1：待支付，2：已支付，3：已关闭，4：已完成，5：已报名，6：已申请退款',
    `message`         VARCHAR(255) NOT NULL DEFAULT '' COMMENT '状态备注',
    `total_amount`    INT          NOT NULL DEFAULT 0 COMMENT '订单总金额，单位分',
    `real_amount`     INT          NOT NULL DEFAULT 0 COMMENT '实付金额，单位分',
    `discount_amount` INT          NOT NULL DEFAULT 0 COMMENT '优惠金额，单位分',
    `pay_channel`     VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '支付渠道',
    `coupon_ids`      JSON                  DEFAULT NULL COMMENT '优惠券id列表',
    `create_time`     DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建订单时间',
    `pay_time`        DATETIME              DEFAULT NULL COMMENT '支付时间',
    `close_time`      DATETIME              DEFAULT NULL COMMENT '订单关闭时间',
    `finish_time`     DATETIME              DEFAULT NULL COMMENT '订单完成时间',
    `refund_time`     DATETIME              DEFAULT NULL COMMENT '申请退款时间',
    `update_time`     DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `creater`         BIGINT       NOT NULL DEFAULT 0 COMMENT '创建人',
    `updater`         BIGINT       NOT NULL DEFAULT 0 COMMENT '更新人',
    `deleted`         TINYINT      NOT NULL DEFAULT 0 COMMENT '逻辑删除',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='订单表';

-- 订单明细表
CREATE TABLE `order_detail` (
    `id`                BIGINT       NOT NULL COMMENT '订单明细id',
    `order_id`          BIGINT       NOT NULL COMMENT '订单id',
    `user_id`           BIGINT       NOT NULL COMMENT '用户id',
    `course_id`         BIGINT       NOT NULL COMMENT '课程id',
    `price`             INT          NOT NULL DEFAULT 0 COMMENT '课程价格',
    `name`              VARCHAR(128) NOT NULL DEFAULT '' COMMENT '课程名称',
    `cover_url`         VARCHAR(255) NOT NULL DEFAULT '' COMMENT '封面地址',
    `valid_duration`    INT          NOT NULL DEFAULT 0 COMMENT '课程学习有效期，单位：月',
    `course_expire_time` DATETIME             DEFAULT NULL COMMENT '课程学习过期时间',
    `discount_amount`   INT          NOT NULL DEFAULT 0 COMMENT '折扣金额',
    `real_pay_amount`   INT          NOT NULL DEFAULT 0 COMMENT '实付金额',
    `status`            TINYINT      NOT NULL DEFAULT 1 COMMENT '订单详情状态，1：待支付，2：已支付，3：已关闭，4：已完成，5：已报名',
    `refund_status`     TINYINT      NOT NULL DEFAULT 0 COMMENT '退款状态，1：待审批，2：取消退款，3：同意退款，4：拒绝退款，5：退款成功，6：退款失败',
    `pay_channel`       VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '支付渠道名称',
    `create_time`       DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time`       DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `creater`           BIGINT       NOT NULL DEFAULT 0 COMMENT '创建人',
    `updater`           BIGINT       NOT NULL DEFAULT 0 COMMENT '更新人',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='订单明细表';

-- 退款申请表
CREATE TABLE `refund_apply` (
    `id`              BIGINT       NOT NULL COMMENT '退款id',
    `order_detail_id` BIGINT       NOT NULL COMMENT '订单明细id',
    `order_id`        BIGINT       NOT NULL COMMENT '订单id',
    `refund_order_no` BIGINT       NOT NULL COMMENT '退款单号',
    `user_id`         BIGINT       NOT NULL COMMENT '订单所属用户id',
    `refund_amount`   INT          NOT NULL DEFAULT 0 COMMENT '退款金额',
    `status`          TINYINT      NOT NULL DEFAULT 1 COMMENT '退款状态，1：待审批，2：取消退款，3：同意退款，4：拒绝退款，5：退款成功，6：退款失败',
    `message`         VARCHAR(255) NOT NULL DEFAULT '' COMMENT '退款状态描述',
    `refund_reason`   VARCHAR(255) NOT NULL DEFAULT '' COMMENT '申请退款原因',
    `question_desc`   TEXT                  COMMENT '退款原因描述',
    `approver`        BIGINT                DEFAULT NULL COMMENT '审批人id',
    `approve_opinion` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '审批意见',
    `remark`          VARCHAR(255) NOT NULL DEFAULT '' COMMENT '审批备注',
    `refund_channel`  VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '退款渠道',
    `failed_reason`   VARCHAR(255) NOT NULL DEFAULT '' COMMENT '退款失败原因',
    `create_time`     DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建退款申请时间',
    `approve_time`    DATETIME              DEFAULT NULL COMMENT '审批时间',
    `finish_time`     DATETIME              DEFAULT NULL COMMENT '退款完成时间',
    `update_time`     DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `creater`         BIGINT       NOT NULL DEFAULT 0 COMMENT '创建人',
    `updater`         BIGINT       NOT NULL DEFAULT 0 COMMENT '更新人',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='退款申请表';


-- ============================================================
-- 5. 支付模块 (tj_pay)
-- ============================================================
CREATE DATABASE IF NOT EXISTS `tj_pay` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;
USE `tj_pay`;

-- 支付渠道表
CREATE TABLE `pay_channel` (
    `id`               BIGINT       NOT NULL AUTO_INCREMENT COMMENT '支付渠道id',
    `name`             VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '渠道名称',
    `channel_code`     VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '支付渠道编码',
    `channel_priority` INT          NOT NULL DEFAULT 0 COMMENT '渠道优先级',
    `channel_icon`     VARCHAR(255) NOT NULL DEFAULT '' COMMENT '渠道图标',
    `status`           TINYINT      NOT NULL DEFAULT 1 COMMENT '支付渠道状态，1：使用中，2：停用',
    `creater`          BIGINT       NOT NULL DEFAULT 0 COMMENT '创建人',
    `updater`          BIGINT       NOT NULL DEFAULT 0 COMMENT '更新人',
    `create_time`      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time`      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='支付渠道表';

-- 支付订单表
CREATE TABLE `pay_order` (
    `id`              BIGINT       NOT NULL COMMENT 'id',
    `biz_order_no`    BIGINT       NOT NULL COMMENT '业务订单号',
    `pay_order_no`    BIGINT       NOT NULL COMMENT '支付单号',
    `biz_user_id`     BIGINT       NOT NULL COMMENT '支付用户id',
    `pay_channel_code` VARCHAR(50) NOT NULL DEFAULT '' COMMENT '支付渠道id',
    `amount`          INT          NOT NULL DEFAULT 0 COMMENT '支付金额，单位为分',
    `pay_type`        TINYINT      NOT NULL DEFAULT 0 COMMENT '支付类型，1：h5,2:小程序，3：公众号，4：扫码',
    `status`          TINYINT      NOT NULL DEFAULT 0 COMMENT '支付状态，0：待提交，1:待支付，2：支付成功，3：支付超时或取消',
    `expand_json`     VARCHAR(500) NOT NULL DEFAULT '' COMMENT '拓展字段',
    `notify_url`      VARCHAR(255) NOT NULL DEFAULT '' COMMENT '业务端回调接口',
    `notify_times`    INT          NOT NULL DEFAULT 0 COMMENT '业务端回调次数',
    `notify_status`   TINYINT      NOT NULL DEFAULT 0 COMMENT '回调状态，0：待回调，1：回调成功，2：回调失败',
    `result_code`     VARCHAR(100) NOT NULL DEFAULT '' COMMENT '第三方返回业务码',
    `result_msg`      VARCHAR(255) NOT NULL DEFAULT '' COMMENT '第三方返回提示信息',
    `pay_success_time` DATETIME             DEFAULT NULL COMMENT '支付成功时间',
    `pay_over_time`   DATETIME              DEFAULT NULL COMMENT '支付超时时间',
    `qr_code_url`     VARCHAR(255) NOT NULL DEFAULT '' COMMENT '支付二维码',
    `create_time`     DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time`     DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `creater`         BIGINT       NOT NULL DEFAULT 0 COMMENT '创建人',
    `updater`         BIGINT       NOT NULL DEFAULT 0 COMMENT '更新人',
    `deleted`         TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '逻辑删除',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='支付订单表';

-- 退款订单表
CREATE TABLE `refund_order` (
    `id`                  BIGINT       NOT NULL COMMENT '主键',
    `biz_order_no`        BIGINT       NOT NULL COMMENT '业务端已支付的订单id',
    `biz_refund_order_no` BIGINT       NOT NULL COMMENT '业务端要退款的订单id',
    `pay_order_no`        BIGINT       NOT NULL COMMENT '支付单号',
    `refund_order_no`     BIGINT       NOT NULL COMMENT '退款单号',
    `refund_amount`       INT          NOT NULL DEFAULT 0 COMMENT '本次退款金额，单位分',
    `total_amount`        INT          NOT NULL DEFAULT 0 COMMENT '总金额，单位分',
    `is_split`            TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '是否是部分退款',
    `pay_channel_code`    VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '支付渠道id',
    `result_code`         VARCHAR(100) NOT NULL DEFAULT '' COMMENT '第三方交易编码',
    `result_msg`          VARCHAR(255) NOT NULL DEFAULT '' COMMENT '第三方交易信息',
    `status`              TINYINT      NOT NULL DEFAULT 0 COMMENT '退款状态，1：退款中，2：退款成功，3：退款失败',
    `refund_channel`      VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '退款渠道',
    `notify_failed_times` INT          NOT NULL DEFAULT 0 COMMENT '业务端退款通知失败次数',
    `notify_status`       TINYINT      NOT NULL DEFAULT 0 COMMENT '退款接口通知状态，0：待通知，1：通知成功，2：通知中，3：通知失败',
    `create_time`         DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '退款单据创建时间',
    `update_time`         DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '退款单据修改时间',
    `creater`             BIGINT       NOT NULL DEFAULT 0 COMMENT '单据创建人',
    `updater`             BIGINT       NOT NULL DEFAULT 0 COMMENT '单据修改人',
    `deleted`             TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '逻辑删除',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='退款订单表';


-- ============================================================
-- 6. 学习模块 (tj_learning)
-- ============================================================
CREATE DATABASE IF NOT EXISTS `tj_learning` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;
USE `tj_learning`;

-- 学生课程表
CREATE TABLE `learning_lesson` (
    `id`                BIGINT   NOT NULL COMMENT '主键',
    `user_id`           BIGINT   NOT NULL COMMENT '学员id',
    `course_id`         BIGINT   NOT NULL COMMENT '课程id',
    `status`            TINYINT  NOT NULL DEFAULT 0 COMMENT '课程状态，0-未学习，1-学习中，2-已学完，3-已失效',
    `week_freq`         INT      NOT NULL DEFAULT 0 COMMENT '每周学习频率',
    `plan_status`       TINYINT  NOT NULL DEFAULT 0 COMMENT '学习计划状态，0-没有计划，1-计划进行中',
    `learned_sections`  INT      NOT NULL DEFAULT 0 COMMENT '已学习小节数量',
    `latest_section_id` BIGINT            DEFAULT NULL COMMENT '最近一次学习的小节id',
    `latest_learn_time` DATETIME          DEFAULT NULL COMMENT '最近一次学习的时间',
    `create_time`       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `expire_time`       DATETIME          DEFAULT NULL COMMENT '过期时间',
    `update_time`       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='学生课程表';

-- 学习记录表
CREATE TABLE `learning_record` (
    `id`          BIGINT      NOT NULL COMMENT '学习记录的id',
    `lesson_id`   BIGINT      NOT NULL COMMENT '对应课表的id',
    `section_id`  BIGINT      NOT NULL COMMENT '对应小节的id',
    `user_id`     BIGINT      NOT NULL COMMENT '用户id',
    `moment`      INT         NOT NULL DEFAULT 0 COMMENT '视频的当前观看时间点，单位秒',
    `finished`    TINYINT(1)  NOT NULL DEFAULT 0 COMMENT '是否完成学习，默认false',
    `create_time` DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '第一次观看时间',
    `finish_time` DATETIME             DEFAULT NULL COMMENT '完成学习的时间',
    `update_time` DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='学习记录表';

-- 笔记表
CREATE TABLE `note` (
    `id`             BIGINT       NOT NULL COMMENT '笔记id',
    `user_id`        BIGINT       NOT NULL COMMENT '用户id',
    `course_id`      BIGINT       NOT NULL COMMENT '课程id',
    `chapter_id`     BIGINT                DEFAULT NULL COMMENT '章id',
    `section_id`     BIGINT                DEFAULT NULL COMMENT '小节id',
    `note_moment`    INT          NOT NULL DEFAULT 0 COMMENT '记录笔记时的视频播放时间，单位秒',
    `content`        TEXT                  COMMENT '笔记内容',
    `is_private`     TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '是否是隐私笔记，默认false',
    `hidden`         TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '是否被折叠（隐藏）默认false',
    `hidden_reason`  VARCHAR(255) NOT NULL DEFAULT '' COMMENT '被隐藏的原因',
    `author_id`      BIGINT       NOT NULL COMMENT '笔记作者id',
    `gathered_note_id` BIGINT              DEFAULT NULL COMMENT '被采集笔记的id',
    `is_gathered`    TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '是否是采集他人的笔记，默认false',
    `create_time`    DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time`    DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='笔记表';

-- 学霸天梯榜
CREATE TABLE `points_board` (
    `id`      BIGINT NOT NULL COMMENT '榜单id',
    `user_id` BIGINT NOT NULL COMMENT '学生id',
    `points`  INT    NOT NULL DEFAULT 0 COMMENT '积分值',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='学霸天梯榜';

-- 学习积分记录表
CREATE TABLE `points_record` (
    `id`          BIGINT   NOT NULL AUTO_INCREMENT COMMENT '积分记录表id',
    `user_id`     BIGINT   NOT NULL COMMENT '用户id',
    `type`        TINYINT  NOT NULL DEFAULT 0 COMMENT '积分方式：1-课程学习，2-每日签到，3-课程问答，4-课程笔记，5-课程评价',
    `points`      INT      NOT NULL DEFAULT 0 COMMENT '积分值',
    `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='学习积分记录表';

-- 互动提问的问题表
CREATE TABLE `interaction_question` (
    `id`               BIGINT       NOT NULL COMMENT '主键，互动问题的id',
    `title`            VARCHAR(255) NOT NULL DEFAULT '' COMMENT '互动问题的标题',
    `description`      TEXT                  COMMENT '问题描述信息',
    `course_id`        BIGINT       NOT NULL COMMENT '所属课程id',
    `chapter_id`       BIGINT                DEFAULT NULL COMMENT '所属课程章id',
    `section_id`       BIGINT                DEFAULT NULL COMMENT '所属课程节id',
    `user_id`          BIGINT       NOT NULL COMMENT '提问学员id',
    `latest_answer_id` BIGINT                DEFAULT NULL COMMENT '最新的一个回答的id',
    `answer_times`     INT          NOT NULL DEFAULT 0 COMMENT '问题下的回答数量',
    `anonymity`        TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '是否匿名，默认false',
    `hidden`           TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '是否被隐藏，默认false',
    `status`           TINYINT      NOT NULL DEFAULT 0 COMMENT '管理端问题状态：0-未查看，1-已查看',
    `create_time`      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '提问时间',
    `update_time`      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='互动提问的问题表';

-- 互动问题的回答或评论表
CREATE TABLE `interaction_reply` (
    `id`             BIGINT     NOT NULL COMMENT '互动问题的回答id',
    `question_id`    BIGINT     NOT NULL COMMENT '互动问题问题id',
    `answer_id`      BIGINT              DEFAULT NULL COMMENT '回复的上级回答id',
    `user_id`        BIGINT     NOT NULL COMMENT '回答者id',
    `content`        TEXT       NOT NULL COMMENT '回答内容',
    `target_user_id` BIGINT              DEFAULT NULL COMMENT '回复的目标用户id',
    `target_reply_id` BIGINT             DEFAULT NULL COMMENT '回复的目标回复id',
    `reply_times`    INT        NOT NULL DEFAULT 0 COMMENT '评论数量',
    `liked_times`    INT        NOT NULL DEFAULT 0 COMMENT '点赞数量',
    `hidden`         TINYINT(1) NOT NULL DEFAULT 0 COMMENT '是否被隐藏，默认false',
    `anonymity`      TINYINT(1) NOT NULL DEFAULT 0 COMMENT '是否匿名，默认false',
    `create_time`    DATETIME   NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time`    DATETIME   NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='互动问题的回答或评论表';


-- ============================================================
-- 7. 考试模块 (tj_exam)
-- ============================================================
CREATE DATABASE IF NOT EXISTS `tj_exam` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;
USE `tj_exam`;

-- 题目表
CREATE TABLE `question` (
    `id`            BIGINT   NOT NULL COMMENT '题目id',
    `name`          TEXT     NOT NULL COMMENT '题干',
    `type`          TINYINT  NOT NULL DEFAULT 0 COMMENT '题目类型，1：单选题，2：多选题，3：不定向选择题，4：判断题，5：主观题',
    `cate_id1`      BIGINT            DEFAULT NULL COMMENT '1级课程分类id',
    `cate_id2`      BIGINT            DEFAULT NULL COMMENT '2级课程分类id',
    `cate_id3`      BIGINT            DEFAULT NULL COMMENT '3级课程分类id',
    `difficulty`    TINYINT  NOT NULL DEFAULT 0 COMMENT '难易度，1：简单，2：中等，3：困难',
    `correct_times` INT      NOT NULL DEFAULT 0 COMMENT '回答正确次数',
    `answer_times`  INT      NOT NULL DEFAULT 0 COMMENT '回答次数',
    `score`         INT      NOT NULL DEFAULT 0 COMMENT '分值',
    `dep_id`        BIGINT            DEFAULT NULL COMMENT '部门id',
    `create_time`   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time`   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `creater`       BIGINT   NOT NULL DEFAULT 0 COMMENT '创建人',
    `updater`       BIGINT   NOT NULL DEFAULT 0 COMMENT '更新人',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='题目表';

-- 问题和业务关联表
CREATE TABLE `question_biz` (
    `id`          BIGINT NOT NULL AUTO_INCREMENT COMMENT '主键',
    `biz_id`      BIGINT NOT NULL COMMENT '业务id',
    `question_id` BIGINT NOT NULL COMMENT '问题id',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='问题和业务关联表';

-- 题目详情表
CREATE TABLE `question_detail` (
    `id`       BIGINT NOT NULL COMMENT '题目id',
    `options`  JSON            DEFAULT NULL COMMENT '选择题选项，json数组格式',
    `answer`   VARCHAR(50) NOT NULL DEFAULT '' COMMENT '选择题正确答案',
    `analysis` TEXT              COMMENT '答案解析',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='题目详情表';


-- ============================================================
-- 8. 消息模块 (tj_message)
-- ============================================================
CREATE DATABASE IF NOT EXISTS `tj_message` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;
USE `tj_message`;

-- 第三方短信模板信息表
CREATE TABLE `message_template` (
    `id`                 BIGINT       NOT NULL COMMENT '短信发送模板id',
    `name`               VARCHAR(100) NOT NULL DEFAULT '' COMMENT '模板名称',
    `platform_code`      VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '第三方短信推送渠道id',
    `sign_name`          VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '签名',
    `third_template_code` VARCHAR(100) NOT NULL DEFAULT '' COMMENT '第三方短信模板code',
    `content`            VARCHAR(500) NOT NULL DEFAULT '' COMMENT '第三方短信模板内容预览',
    `template_id`        BIGINT                DEFAULT NULL COMMENT '通知模板id',
    `status`             TINYINT      NOT NULL DEFAULT 0 COMMENT '短信模板状态，0-禁用，1-启用',
    `creater`            BIGINT       NOT NULL DEFAULT 0 COMMENT '创建人',
    `updater`            BIGINT       NOT NULL DEFAULT 0 COMMENT '更新人',
    `create_time`        DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time`        DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='第三方短信模板信息表';

-- 系统通告任务表
CREATE TABLE `notice_task` (
    `id`          BIGINT       NOT NULL COMMENT '公告任务id',
    `template_id` BIGINT       NOT NULL COMMENT '任务对应的通知模板id',
    `name`        VARCHAR(100) NOT NULL DEFAULT '' COMMENT '任务名称',
    `partial`     TINYINT(1)   NOT NULL DEFAULT 0 COMMENT 'true-通知所有人;false-通知部分人',
    `push_time`   DATETIME              DEFAULT NULL COMMENT '任务预期执行时间',
    `max_times`   INT          NOT NULL DEFAULT 0 COMMENT '任务重复执行次数上限',
    `interval`    INT          NOT NULL DEFAULT 0 COMMENT '任务延迟执行时间间隔，单位是分钟',
    `expire_time` DATETIME              DEFAULT NULL COMMENT '任务失效时间',
    `finished`    TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '任务是否已经完成',
    `creater`     BIGINT       NOT NULL DEFAULT 0 COMMENT '创建人',
    `updater`     BIGINT       NOT NULL DEFAULT 0 COMMENT '更新人',
    `create_time` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='系统通告任务表';

-- 通知模板表
CREATE TABLE `notice_template` (
    `id`            BIGINT       NOT NULL COMMENT '通知模板id',
    `name`          VARCHAR(100) NOT NULL DEFAULT '' COMMENT '通知模板名称',
    `code`          VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '通知模板代号',
    `type`          TINYINT      NOT NULL DEFAULT 0 COMMENT '通知类型：0-系统通知，1-笔记通知，2-问答通知，3-其它通知',
    `status`        TINYINT      NOT NULL DEFAULT 0 COMMENT '模板状态: 0-草稿，1-使用中，2-停用',
    `title`         VARCHAR(200) NOT NULL DEFAULT '' COMMENT '通知标题',
    `content`       TEXT                  COMMENT '通知内容模板',
    `is_sms_template` TINYINT(1) NOT NULL DEFAULT 0 COMMENT '是否包含第三方短信模板',
    `creater`       BIGINT       NOT NULL DEFAULT 0 COMMENT '创建人',
    `updater`       BIGINT       NOT NULL DEFAULT 0 COMMENT '更新人',
    `create_time`   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time`   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='通知模板表';

-- 公告表
CREATE TABLE `public_notice` (
    `id`          BIGINT       NOT NULL COMMENT '公告id',
    `type`        TINYINT      NOT NULL DEFAULT 0 COMMENT '公告类型',
    `title`       VARCHAR(200) NOT NULL DEFAULT '' COMMENT '公告标题',
    `content`     TEXT                  COMMENT '公告通知内容',
    `push_time`   DATETIME              DEFAULT NULL COMMENT '公告预期发送时间',
    `create_time` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '通知发布时间',
    `expire_time` DATETIME              DEFAULT NULL COMMENT '通知失效时间',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='公告表';

-- 第三方短信平台表
CREATE TABLE `sms_third_platform` (
    `id`          BIGINT      NOT NULL AUTO_INCREMENT COMMENT '短信平台id',
    `name`        VARCHAR(50) NOT NULL DEFAULT '' COMMENT '短信平台名称',
    `code`        VARCHAR(20) NOT NULL DEFAULT '' COMMENT '短信平台代码',
    `priority`    INT         NOT NULL DEFAULT 0 COMMENT '数字越小优先级越高',
    `status`      TINYINT     NOT NULL DEFAULT 0 COMMENT '短信平台状态：0-禁用，1-启用',
    `creater`     BIGINT      NOT NULL DEFAULT 0 COMMENT '创建人',
    `updater`     BIGINT      NOT NULL DEFAULT 0 COMMENT '更新人',
    `create_time` DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time` DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='第三方短信平台表';

-- 用户通知记录表
CREATE TABLE `user_inbox` (
    `id`          BIGINT       NOT NULL COMMENT '用户通知id',
    `user_id`     BIGINT       NOT NULL COMMENT '用户id',
    `type`        TINYINT      NOT NULL DEFAULT 0 COMMENT '通知类型：0-系统通知，1-笔记通知，2-问答通知，3-其它通知',
    `title`       VARCHAR(200) NOT NULL DEFAULT '' COMMENT '通知标题',
    `content`     TEXT                  COMMENT '通知或私信内容',
    `is_read`     TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '公告是否已读',
    `publisher`   BIGINT       NOT NULL DEFAULT 0 COMMENT '通知的发送者id，0则代表是系统',
    `push_time`   DATETIME              DEFAULT NULL COMMENT '消息推送时间',
    `expire_time` DATETIME              DEFAULT NULL COMMENT '过期时间',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='用户通知记录表';


-- ============================================================
-- 9. 媒体模块 (tj_media)
-- ============================================================
CREATE DATABASE IF NOT EXISTS `tj_media` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;
USE `tj_media`;

-- 文件表
CREATE TABLE `file` (
    `id`          BIGINT       NOT NULL COMMENT '主键，文件id',
    `key`         VARCHAR(255) NOT NULL DEFAULT '' COMMENT '文件在云端的唯一标示',
    `filename`    VARCHAR(255) NOT NULL DEFAULT '' COMMENT '文件上传时的名称',
    `request_id`  VARCHAR(100) NOT NULL DEFAULT '' COMMENT '请求id',
    `status`      TINYINT      NOT NULL DEFAULT 1 COMMENT '状态：1-待上传 2-已上传,未使用 3-已使用',
    `platform`    TINYINT      NOT NULL DEFAULT 1 COMMENT '状态：1-腾讯 2-阿里',
    `create_time` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `creater`     BIGINT       NOT NULL DEFAULT 0 COMMENT '创建者',
    `updater`     BIGINT       NOT NULL DEFAULT 0 COMMENT '更新者',
    `deleted`     TINYINT      NOT NULL DEFAULT 0 COMMENT '逻辑删除',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='文件表';

-- 媒资表
CREATE TABLE `media` (
    `id`          BIGINT       NOT NULL COMMENT '主键',
    `file_id`     VARCHAR(100) NOT NULL DEFAULT '' COMMENT '文件在云端的唯一标示',
    `filename`    VARCHAR(255) NOT NULL DEFAULT '' COMMENT '文件名称',
    `media_url`   VARCHAR(500) NOT NULL DEFAULT '' COMMENT '媒体播放地址',
    `cover_url`   VARCHAR(500) NOT NULL DEFAULT '' COMMENT '媒体封面地址',
    `duration`    FLOAT        NOT NULL DEFAULT 0 COMMENT '视频时长，单位秒',
    `request_id`  VARCHAR(100) NOT NULL DEFAULT '' COMMENT '请求id',
    `status`      TINYINT      NOT NULL DEFAULT 1 COMMENT '状态：1-上传中，2-已上传',
    `size`        BIGINT       NOT NULL DEFAULT 0 COMMENT '媒资大小，单位字节',
    `create_time` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `creater`     BIGINT       NOT NULL DEFAULT 0 COMMENT '创建者',
    `updater`     BIGINT       NOT NULL DEFAULT 0 COMMENT '更新者',
    `deleted`     TINYINT      NOT NULL DEFAULT 0 COMMENT '逻辑删除',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='媒资表';


-- ============================================================
-- 10. 营销模块 (tj_promotion)
-- ============================================================
CREATE DATABASE IF NOT EXISTS `tj_promotion` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;
USE `tj_promotion`;

-- 优惠券规则表
CREATE TABLE `coupon` (
    `id`                 BIGINT   NOT NULL COMMENT '优惠券id',
    `name`               VARCHAR(100) NOT NULL DEFAULT '' COMMENT '优惠券名称',
    `type`               TINYINT  NOT NULL DEFAULT 1 COMMENT '优惠券类型，1：普通券',
    `discount_type`      TINYINT  NOT NULL DEFAULT 0 COMMENT '折扣类型，1：满减，2：每满减，3：折扣，4：无门槛',
    `specific`           TINYINT(1) NOT NULL DEFAULT 0 COMMENT '是否限定作用范围',
    `discount_value`     INT      NOT NULL DEFAULT 0 COMMENT '折扣值',
    `threshold_amount`   INT      NOT NULL DEFAULT 0 COMMENT '使用门槛，0：表示无门槛',
    `max_discount_amount` INT     NOT NULL DEFAULT 0 COMMENT '最高优惠金额，0：表示没有限制',
    `obtain_way`         TINYINT  NOT NULL DEFAULT 1 COMMENT '获取方式：1：手动领取，2：兑换码',
    `issue_begin_time`   DATETIME          DEFAULT NULL COMMENT '开始发放时间',
    `issue_end_time`     DATETIME          DEFAULT NULL COMMENT '结束发放时间',
    `term_days`          INT      NOT NULL DEFAULT 0 COMMENT '优惠券有效期天数，0：表示指定有效期',
    `term_begin_time`    DATETIME          DEFAULT NULL COMMENT '优惠券有效期开始时间',
    `term_end_time`      DATETIME          DEFAULT NULL COMMENT '优惠券有效期结束时间',
    `status`             TINYINT  NOT NULL DEFAULT 1 COMMENT '优惠券配置状态，1：待发放，2：未开始，3：进行中，4：已结束，5：暂停',
    `total_num`          INT      NOT NULL DEFAULT 0 COMMENT '总数量',
    `issue_num`          INT      NOT NULL DEFAULT 0 COMMENT '已发行数量',
    `used_num`           INT      NOT NULL DEFAULT 0 COMMENT '已使用数量',
    `user_limit`         INT      NOT NULL DEFAULT 1 COMMENT '每个人限领的数量',
    `ext_param`          VARCHAR(500) NOT NULL DEFAULT '' COMMENT '拓展参数字段',
    `create_time`        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time`        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `creater`            BIGINT   NOT NULL DEFAULT 0 COMMENT '创建人',
    `updater`            BIGINT   NOT NULL DEFAULT 0 COMMENT '更新人',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='优惠券规则表';

-- 优惠券作用范围表
CREATE TABLE `coupon_scope` (
    `id`        BIGINT NOT NULL AUTO_INCREMENT COMMENT '主键',
    `type`      TINYINT NOT NULL DEFAULT 0 COMMENT '范围限定类型：1-分类，2-课程',
    `coupon_id` BIGINT NOT NULL COMMENT '优惠券id',
    `biz_id`    BIGINT NOT NULL COMMENT '优惠券作用范围的业务id',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='优惠券作用范围表';

-- 兑换码表
CREATE TABLE `exchange_code` (
    `id`                INT      NOT NULL COMMENT '兑换码id',
    `code`              VARCHAR(50) NOT NULL DEFAULT '' COMMENT '兑换码',
    `status`            TINYINT  NOT NULL DEFAULT 1 COMMENT '兑换码状态，1：待兑换，2：已兑换，3：兑换活动已结束',
    `user_id`           BIGINT            DEFAULT NULL COMMENT '兑换人',
    `type`              TINYINT  NOT NULL DEFAULT 1 COMMENT '兑换类型，1：优惠券',
    `exchange_target_id` BIGINT           DEFAULT NULL COMMENT '兑换码目标id',
    `create_time`       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `expired_time`      DATETIME          DEFAULT NULL COMMENT '兑换码过期时间',
    `update_time`       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='兑换码表';

-- 促销活动表
CREATE TABLE `promotion` (
    `id`          BIGINT       NOT NULL COMMENT '促销活动id',
    `name`        VARCHAR(100) NOT NULL DEFAULT '' COMMENT '活动名称',
    `type`        TINYINT      NOT NULL DEFAULT 0 COMMENT '促销活动类型：1-优惠券，2-分销',
    `hot`         TINYINT      NOT NULL DEFAULT 0 COMMENT '是否是热门活动',
    `begin_time`  DATETIME              DEFAULT NULL COMMENT '活动开始时间',
    `end_time`    DATETIME              DEFAULT NULL COMMENT '活动结束时间',
    `create_time` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `creater`     BIGINT       NOT NULL DEFAULT 0 COMMENT '创建人',
    `updater`     BIGINT       NOT NULL DEFAULT 0 COMMENT '更新人',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='促销活动表';

-- 用户优惠券记录表
CREATE TABLE `user_coupon` (
    `id`             BIGINT   NOT NULL COMMENT '用户券id',
    `user_id`        BIGINT   NOT NULL COMMENT '优惠券的拥有者',
    `coupon_id`      BIGINT   NOT NULL COMMENT '优惠券模板id',
    `term_begin_time` DATETIME          DEFAULT NULL COMMENT '优惠券有效期开始时间',
    `term_end_time`  DATETIME          DEFAULT NULL COMMENT '优惠券有效期结束时间',
    `used_time`      DATETIME          DEFAULT NULL COMMENT '优惠券使用时间（核销时间）',
    `status`         TINYINT  NOT NULL DEFAULT 1 COMMENT '优惠券状态，1：未使用，2：已使用，3：已失效',
    `create_time`    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time`    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='用户优惠券记录表';


-- ============================================================
-- 11. 评论模块 (tj_remark)
-- ============================================================
CREATE DATABASE IF NOT EXISTS `tj_remark` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;
USE `tj_remark`;

-- 点赞记录表
CREATE TABLE `liked_record` (
    `id`          BIGINT       NOT NULL AUTO_INCREMENT COMMENT '主键id',
    `user_id`     BIGINT       NOT NULL COMMENT '用户id',
    `biz_id`      BIGINT       NOT NULL COMMENT '点赞的业务id',
    `biz_type`    VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '点赞的业务类型',
    `create_time` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='点赞记录表';


-- ============================================================
-- 12. 搜索模块 (tj_search)
-- 注：Course为Elasticsearch文档，非MySQL表
-- ============================================================
CREATE DATABASE IF NOT EXISTS `tj_search` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;
USE `tj_search`;

-- 用户兴趣表
CREATE TABLE `interests` (
    `id`          BIGINT       NOT NULL COMMENT '主键，对应用户id',
    `interests`   VARCHAR(500) NOT NULL DEFAULT '' COMMENT '感兴趣的二级分类id，以逗号分隔',
    `create_time` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='用户兴趣表';


-- ============================================================
-- 13. AI模块 (tj_aigc)
-- ============================================================
CREATE DATABASE IF NOT EXISTS `tj_aigc` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;
USE `tj_aigc`;

-- 对话记录表
CREATE TABLE `chat_record` (
    `id`              BIGINT       NOT NULL COMMENT '数据id',
    `conversation_id` VARCHAR(100) NOT NULL COMMENT '对话id',
    `data`            TEXT                  DEFAULT NULL COMMENT '对话数据',
    `create_time`     DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time`     DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `creater`         BIGINT       NOT NULL DEFAULT 0 COMMENT '创建人',
    `updater`         BIGINT       NOT NULL DEFAULT 0 COMMENT '更新人',
    PRIMARY KEY (`id`) USING BTREE,
    INDEX `conversation_id_index` (`conversation_id`) USING BTREE,
    INDEX `create_time_index` (`create_time`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='对话记录';

-- 对话会话表
CREATE TABLE `chat_session` (
    `id`          BIGINT       NOT NULL COMMENT '数据id',
    `session_id`  VARCHAR(100) NOT NULL DEFAULT '' COMMENT '会话id',
    `user_id`     BIGINT       NOT NULL COMMENT '用户id',
    `title`       VARCHAR(200) NOT NULL DEFAULT '' COMMENT '会话标题',
    `create_time` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `creater`     BIGINT       NOT NULL DEFAULT 0 COMMENT '创建人',
    `updater`     BIGINT       NOT NULL DEFAULT 0 COMMENT '更新人',
    PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='对话会话表';


-- ============================================================
-- 14. 数据模块 (tj_data)
-- 注：该模块无实体类，无MySQL表
-- ============================================================
