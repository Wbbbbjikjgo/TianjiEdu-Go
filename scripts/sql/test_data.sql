-- ============================================================
-- 天机学堂 测试数据
-- ============================================================

-- 1. 用户数据
USE `tj_user`;
INSERT IGNORE INTO `user` (`id`, `username`, `cell_phone`, `password`, `status`, `type`) VALUES
(1, '张三', '13800138001', '$2a$10$N.zmdr9k7uOCQb376NoUnuTJ8iAt6Z5EHsM8lE9lBOsl7iKTVKIUi', 1, 2),
(2, '李四', '13800138002', '$2a$10$N.zmdr9k7uOCQb376NoUnuTJ8iAt6Z5EHsM8lE9lBOsl7iKTVKIUi', 1, 2),
(3, '王老师', '13800138003', '$2a$10$N.zmdr9k7uOCQb376NoUnuTJ8iAt6Z5EHsM8lE9lBOsl7iKTVKIUi', 1, 3);

INSERT IGNORE INTO `user_detail` (`id`, `type`, `name`, `gender`, `icon`, `intro`) VALUES
(1, 2, '张三', 0, '', '热爱编程的学员'),
(2, 2, '李四', 1, '', '前端开发学习者'),
(3, 3, '王老师', 0, '', '资深Java讲师，10年开发经验');

-- 2. 课程分类
USE `tj_course`;
INSERT IGNORE INTO `category` (`id`, `name`, `parent_id`, `level`, `priority`, `status`) VALUES
(1, '前端开发', 0, 1, 1, 1),
(2, '后端开发', 0, 1, 2, 1),
(3, '数据库', 0, 1, 3, 1),
(4, '人工智能', 0, 1, 4, 1),
(10, 'Vue', 1, 2, 1, 1),
(11, 'React', 1, 2, 2, 1),
(12, 'TypeScript', 1, 2, 3, 1),
(20, 'Java', 2, 2, 1, 1),
(21, 'Go', 2, 2, 2, 1),
(22, 'Python', 2, 2, 3, 1),
(30, 'MySQL', 3, 2, 1, 1),
(31, 'Redis', 3, 2, 2, 1),
(40, '机器学习', 4, 2, 1, 1),
(41, '大模型应用', 4, 2, 2, 1),
(100, 'Vue3实战', 10, 3, 1, 1),
(200, 'SpringBoot', 20, 3, 1, 1),
(201, 'Go微服务', 21, 3, 1, 1),
(220, 'Python基础', 22, 3, 1, 1),
(410, 'LLM应用开发', 41, 3, 1, 1);

-- 3. 课程数据（status=2 已上架）
INSERT IGNORE INTO `course` (`id`, `name`, `course_type`, `cover_url`, `first_cate_id`, `second_cate_id`, `third_cate_id`, `free`, `price`, `status`, `score`, `section_num`, `media_duration`, `valid_duration`) VALUES
(1001, 'Vue3+TypeScript企业级实战', 2, 'https://via.placeholder.com/300x170/42b883/fff?text=Vue3', 1, 10, 100, 0, 29900, 2, 48, 128, 45600, 12),
(1002, 'React18+Next.js全栈开发', 2, 'https://via.placeholder.com/300x170/61dafb/fff?text=React', 1, 11, 100, 0, 35900, 2, 47, 156, 52800, 12),
(1003, 'TypeScript从入门到精通', 2, 'https://via.placeholder.com/300x170/3178c6/fff?text=TS', 1, 12, 100, 1, 0, 2, 45, 68, 18000, 0),
(2001, 'Java零基础到就业', 2, 'https://via.placeholder.com/300x170/f89820/fff?text=Java', 2, 20, 200, 0, 49900, 2, 49, 320, 108000, 24),
(2002, 'SpringBoot3微服务实战', 2, 'https://via.placeholder.com/300x170/6db33f/fff?text=Spring', 2, 20, 200, 0, 39900, 2, 46, 186, 62400, 12),
(2003, 'Go语言微服务架构实战', 2, 'https://via.placeholder.com/300x170/00add8/fff?text=Go', 2, 21, 201, 0, 36900, 2, 48, 142, 48600, 12),
(2004, 'Python数据分析与可视化', 2, 'https://via.placeholder.com/300x170/3776ab/fff?text=Python', 2, 22, 220, 1, 0, 2, 44, 86, 28800, 0),
(3001, 'MySQL性能优化实战', 2, 'https://via.placeholder.com/300x170/4479a1/fff?text=MySQL', 3, 30, 30, 0, 19900, 2, 47, 76, 25200, 12),
(3002, 'Redis高并发缓存架构', 2, 'https://via.placeholder.com/300x170/dc382d/fff?text=Redis', 3, 31, 31, 0, 24900, 2, 46, 92, 30600, 12),
(4001, '大模型LLM应用开发实战', 2, 'https://via.placeholder.com/300x170/9b59b6/fff?text=LLM', 4, 41, 410, 0, 59900, 2, 50, 168, 56400, 24),
(4002, '机器学习算法入门', 2, 'https://via.placeholder.com/300x170/e74c3c/fff?text=ML', 4, 40, 40, 1, 0, 2, 43, 96, 32400, 0);

-- 4. 课程内容
INSERT IGNORE INTO `course_content` (`id`, `course_introduce`, `use_people`) VALUES
(1001, '本课程从Vue3组合式API出发，结合TypeScript，带你完成一个企业级中后台项目。涵盖Pinia状态管理、Vue Router路由、Element Plus组件库等核心技术。', '有HTML/CSS/JS基础，想深入学习Vue3的开发者'),
(1002, 'React18+Next.js全栈开发，涵盖SSR、SSG、API Routes、Prisma ORM等现代全栈技术。', '有React基础，想学习全栈开发的工程师'),
(1003, 'TypeScript系统学习，从类型系统到高级泛型，从装饰器到工程化实践。', '所有前端开发者'),
(2001, 'Java零基础到就业，涵盖JavaSE、MySQL、JavaWeb、SSM、SpringBoot、微服务等完整技术栈。', '零基础想转行Java的学员'),
(2002, 'SpringBoot3+SpringCloud Alibaba微服务实战，涵盖Nacos、Gateway、Sentinel、Seata等组件。', '有Java基础，想学习微服务架构的开发者'),
(2003, 'Go语言+Go-Zero微服务架构实战，涵盖gRPC、服务发现、链路追踪、容器化部署等。', '有编程基础，想学习Go微服务的开发者'),
(2004, 'Python数据分析入门，涵盖NumPy、Pandas、Matplotlib等核心库。', '对数据分析感兴趣的初学者'),
(3001, 'MySQL性能优化，涵盖索引优化、SQL调优、分库分表、读写分离等实战技巧。', '有MySQL基础的后端开发者'),
(3002, 'Redis高并发缓存架构设计，涵盖缓存穿透/击穿/雪崩、分布式锁、集群方案等。', '有Redis基础的后端开发者'),
(4001, '大模型LLM应用开发，涵盖Prompt Engineering、RAG、Agent、LangChain、Eino等前沿技术。', '有编程基础，想进入AI领域的开发者'),
(4002, '机器学习算法入门，涵盖线性回归、决策树、SVM、神经网络等经典算法。', '对AI/ML感兴趣的学员');

-- 5. 课程老师关联
INSERT IGNORE INTO `course_teacher` (`id`, `course_id`, `teacher_id`, `is_show`, `c_index`) VALUES
(1, 1001, 3, 1, 1),
(2, 2001, 3, 1, 1),
(3, 2003, 3, 1, 1),
(4, 4001, 3, 1, 1);
