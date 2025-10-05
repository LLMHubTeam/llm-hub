import React, {useContext, useEffect, useState} from 'react';
import {Button, Input, Typography} from '@douyinfe/semi-ui';
import {API, copy, showError, showSuccess} from '../../helpers';
import {useIsMobile} from '../../hooks/common/useIsMobile';
import {StatusContext} from '../../context/Status';
import {useActualTheme} from '../../context/Theme';
import {marked} from 'marked';
import {useTranslation} from 'react-i18next';
import {IconCopy, IconPlay} from '@douyinfe/semi-icons';
import {Code, Globe, Shield, Zap} from 'lucide-react';
import {Link} from 'react-router-dom';
import NoticeModal from '../../components/layout/NoticeModal';
import {
    Claude,
    Cline,
    Cursor,
    DeepSeek,
    Dify,
    Doc2X,
    Doubao,
    FastGPT,
    Gemini,
    Gradio,
    Grok,
    Kimi,
    LobeHub,
    N8n,
    OpenAI,
    OpenWebUI,
    Qwen,
    Zhipu
} from '@lobehub/icons';

const {Text} = Typography;

const Home = () => {
    const {t, i18n} = useTranslation();
    const [statusState] = useContext(StatusContext);
    const actualTheme = useActualTheme();
    const [homePageContentLoaded, setHomePageContentLoaded] = useState(false);
    const [homePageContent, setHomePageContent] = useState('');
    const [noticeVisible, setNoticeVisible] = useState(false);
    const [statsCounter, setStatsCounter] = useState({requests: 0, users: 0, models: 0});
    const [isVisible, setIsVisible] = useState(false);
    const isMobile = useIsMobile();
    const isDemoSiteMode = statusState?.status?.demo_site_enabled || false;
    const docsLink = statusState?.status?.docs_link || '';
    const serverAddress = 'https://api.llmhub.com.cn';
    const isChinese = i18n.language.startsWith('zh');

    // 用户评价数据 - 更新内容，移除avatar和星级
    const testimonials = [
        {
            name: t('张伟'),
            role: t('AI创业公司CTO'),
            content: t('使用这个网关后，我们的API调用成本降低了60%，稳定性也大幅提升。')
        },
        {
            name: t('徐港'),
            role: t('独立开发者'),
            content: t('集成非常简单，几分钟就完成了迁移，现在可以随意切换不同的AI模型。')
        },
        {
            name: t('黄婕'),
            role: t('产品经理'),
            content: t('统一的API接口让我们的开发效率提升了300%，强烈推荐！')
        },
        {
            name: t('陈金国'),
            role: t('培训机构负责人'),
            content: t('通过AI分析，我们能精准发现每个学生的学习弱项，个性化教学效果显著提升。')
        },
        {
            name: t('李岩'),
            role: t('研究生'),
            content: t('AI帮助我大幅提升了论文写作效率，从文献综述到语言润色都很有帮助。')
        },
        {
            name: t('王伟'),
            role: t('电商平台运营总监'),
            content: t('自从接入这个AI网关，我们的客户服务响应时间缩短了70%，用户满意度大幅提升。')
        }
    ];

    // 统计数字动画
    useEffect(() => {
        setIsVisible(true);
        let frameId;
        let isMounted = true; // 添加挂载状态标记

        const start = performance.now();
        const duration = 2000;
        const targetStats = {requests: 1250000, users: 15000, models: 100};

        const animate = (now) => {
            if (!isMounted) return; // 防止组件卸载后继续执行

            const progress = Math.min((now - start) / duration, 1);

            // 使用更高效的计算方式
            const currentStats = {
                requests: Math.floor(targetStats.requests * progress),
                users: Math.floor(targetStats.users * progress),
                models: Math.floor(targetStats.models * progress),
            };

            setStatsCounter(currentStats);

            if (progress < 1) {
                frameId = requestAnimationFrame(animate);
            } else {
                // 确保最终值准确
                setStatsCounter(targetStats);
            }
        };

        frameId = requestAnimationFrame(animate);

        return () => {
            isMounted = false;
            if (frameId) {
                cancelAnimationFrame(frameId);
            }
        };
    }, []);

    const displayHomePageContent = async () => {
        setHomePageContent(localStorage.getItem('home_page_content') || '');
        const res = await API.get('/api/home_page_content');
        const {success, message, data} = res.data;
        if (success) {
            let content = data;
            if (!data.startsWith('https://')) {
                content = marked.parse(data);
            }
            setHomePageContent(content);
            localStorage.setItem('home_page_content', content);

            // 如果内容是 URL，则发送主题模式
            if (data.startsWith('https://')) {
                const iframe = document.querySelector('iframe');
                if (iframe) {
                    iframe.onload = () => {
                        iframe.contentWindow.postMessage({themeMode: actualTheme}, '*');
                        iframe.contentWindow.postMessage({lang: i18n.language}, '*');
                    };
                }
            }
        } else {
            showError(message);
            setHomePageContent('加载首页内容失败...');
        }
        setHomePageContentLoaded(true);
    };

    const handleCopyBaseURL = async () => {
        const ok = await copy(serverAddress);
        if (ok) {
            showSuccess(t('已复制到剪切板'));
        }
    };

    useEffect(() => {
        const checkNoticeAndShow = async () => {
            const lastCloseDate = localStorage.getItem('notice_close_date');
            const today = new Date().toDateString();
            if (lastCloseDate !== today) {
                try {
                    const res = await API.get('/api/notice');
                    const {success, data} = res.data;
                    if (success && data && data.trim() !== '') {
                        setNoticeVisible(true);
                    }
                } catch (error) {
                    console.error('获取公告失败:', error);
                }
            }
        };

        checkNoticeAndShow();
    }, []);

    useEffect(() => {
        displayHomePageContent().then();
    }, []);

    // 特性数据 - 使用Lucide React图标
    const features = [
        {
            icon: <Zap style={{color: '#1890ff'}} size={32}/>,
            title: t('极速响应'),
            description: t('毫秒级延迟，全球CDN加速，确保最佳性能体验')
        },
        {
            icon: <Shield style={{color: '#52c41a'}} size={32}/>,
            title: t('安全可靠'),
            description: t('企业级安全保障，数据加密传输，100%隐私保护')
        },
        {
            icon: <Code style={{color: '#722ed1'}} size={32}/>,
            title: t('简单集成'),
            description: t('一行代码接入，兼容OpenAI格式，无需修改现有代码')
        },
        {
            icon: <Globe style={{color: '#fa8c16'}} size={32}/>,
            title: t('全球覆盖'),
            description: t('多节点部署，覆盖全球主要地区，服务稳定不掉线')
        }
    ];

    return (
        <div className="w-full overflow-x-hidden">
            <NoticeModal
                visible={noticeVisible}
                onClose={() => setNoticeVisible(false)}
                isMobile={isMobile}
            />
            {homePageContentLoaded && homePageContent === '' ? (
                <div className="w-full overflow-x-hidden enhanced-homepage">
                    {/* Enhanced Hero Section */}
                    <section className="enhanced-hero-section">
                        {/* 背景模糊渲染球 */}
                        <div className="blur-ball blur-ball-indigo"/>
                        <div className="blur-ball blur-ball-teal"/>

                        <div className="enhanced-hero-content">
                            <div className={`enhanced-hero-title ${isVisible ? 'visible' : ''}`}>
                                <h1 className={`enhanced-main-title ${isChinese ? 'tracking-wide md:tracking-wider' : ''}`}>
                                    {t('一站式')}<br/>
                                    <span className="shine-text enhanced-highlight">
                                        {t('人工智能集成平台')}
                                    </span>
                                </h1>
                            </div>

                            {/* 实时统计 */}
                            <div className={`enhanced-stats ${isVisible ? 'visible' : ''}`}>
                                <div className="enhanced-stat-item">
                                    <div className="enhanced-stat-number">
                                        {statsCounter.requests.toLocaleString()}+
                                    </div>
                                    <div className="enhanced-stat-label">
                                        {t('API请求处理')}
                                    </div>
                                </div>
                                <div className="enhanced-stat-item">
                                    <div className="enhanced-stat-number">
                                        {statsCounter.users.toLocaleString()}+
                                    </div>
                                    <div className="enhanced-stat-label">
                                        {t('活跃开发者')}
                                    </div>
                                </div>
                                <div className="enhanced-stat-item">
                                    <div className="enhanced-stat-number">
                                        {statsCounter.models}+
                                    </div>
                                    <div className="enhanced-stat-label">
                                        {t('AI模型支持')}
                                    </div>
                                </div>
                            </div>

                            {/* BASE URL 与端点选择 */}
                            <div className={`enhanced-api-showcase ${isVisible ? 'visible' : ''}`}>
                                <div className="enhanced-api-card">
                                    <div className="enhanced-api-header">
                                        <span className="enhanced-api-label">API Endpoint</span>
                                        <div className="enhanced-status-indicator">
                                            <div className="enhanced-status-dot"></div>
                                            <span className="enhanced-status-text">
                                                {t('在线服务')}
                                            </span>
                                        </div>
                                    </div>
                                    <div className="enhanced-api-input-group">
                                        <Input
                                            readonly
                                            value={serverAddress}
                                            className="enhanced-api-input"
                                            size={isMobile ? 'default' : 'large'}
                                            suffix={
                                                <div className="flex items-center gap-2">
                                                    <Button
                                                        type="primary"
                                                        onClick={handleCopyBaseURL}
                                                        icon={<IconCopy/>}
                                                        className="!rounded-full"
                                                    />
                                                </div>
                                            }
                                        />
                                    </div>
                                </div>
                            </div>

                            {/* CTA 按钮 */}
                            <div className={`enhanced-cta-buttons ${isVisible ? 'visible' : ''}`}>
                                <Link to="/console">
                                    <Button
                                        theme="solid"
                                        type="primary"
                                        size={isMobile ? "default" : "large"}
                                        className="enhanced-primary-btn"
                                        icon={<IconPlay/>}
                                    >
                                        {t('获取密钥')}
                                    </Button>
                                </Link>
                            </div>

                            {/* 框架兼容性图标 - 使用指定的模型图标 */}
                            <div className="enhanced-models-section">
                                <div className="enhanced-models-header">
                                    <Text type="tertiary" className="enhanced-models-title">
                                        {t('探索 GPT-5、Claude Opus 4.1、Grok 4、Gemini 2.5 Pro 等全球顶尖大模型')}
                                    </Text>
                                </div>
                                <div className="enhanced-models-grid">
                                    <div className="enhanced-model-icon">
                                        <OpenAI size={40}/>
                                    </div>
                                    <div className="enhanced-model-icon">
                                        <Claude.Color size={40}/>
                                    </div>
                                    <div className="enhanced-model-icon">
                                        <Grok size={40}/>
                                    </div>
                                    <div className="enhanced-model-icon">
                                        <Gemini.Color size={40}/>
                                    </div>
                                    <div className="enhanced-model-icon">
                                        <DeepSeek.Color size={40}/>
                                    </div>
                                    <div className="enhanced-model-icon">
                                        <Qwen.Color size={40}/>
                                    </div>
                                    <div className="enhanced-model-icon">
                                        <Doubao.Color size={40}/>
                                    </div>
                                    <div className="enhanced-model-icon">
                                        <Kimi.Color size={40}/>
                                    </div>
                                    <div className="enhanced-model-icon">
                                        <Zhipu.Color size={40}/>
                                    </div>
                                </div>
                            </div>

                            {/* 支持的应用部分 */}
                            <div className="enhanced-models-section">
                                <div className="enhanced-models-header">
                                    <Text type="tertiary" className="enhanced-models-title">
                                        {t('一键接入，更低成本，更高稳定性，更简单集成')}
                                    </Text>
                                </div>
                                <div className="enhanced-models-grid">
                                    <div className="enhanced-model-icon">
                                        <Cline size={40}/>
                                    </div>
                                    <div className="enhanced-model-icon">
                                        <Cursor size={40}/>
                                    </div>
                                    <div className="enhanced-model-icon">
                                        <Dify.Color size={40}/>
                                    </div>
                                    <div className="enhanced-model-icon">
                                        <N8n.Color size={40}/>
                                    </div>
                                    <div className="enhanced-model-icon">
                                        <Doc2X.Color size={40}/>
                                    </div>
                                    <div className="enhanced-model-icon">
                                        <FastGPT.Color size={40}/>
                                    </div>
                                    <div className="enhanced-model-icon">
                                        <Gradio.Color size={40}/>
                                    </div>
                                    <div className="enhanced-model-icon">
                                        <OpenWebUI size={40}/>
                                    </div>
                                    <div className="enhanced-model-icon">
                                        <LobeHub.Color size={40}/>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </section>

                    {/* Features Section */}
                    <section className="enhanced-features-section">
                        <div className="enhanced-container">
                            <div className="enhanced-section-header">
                                <h2 className="enhanced-section-title">
                                    {t('为什么选择我们？')}
                                </h2>
                                <p className="enhanced-section-subtitle">
                                    {t('专业、可靠、高效的AI API网关服务')}
                                </p>
                            </div>
                            <div className="enhanced-features-grid">
                                {features.map((feature, index) => (
                                    <div key={index} className="enhanced-feature-card">
                                        <div className="enhanced-feature-icon">
                                            {feature.icon}
                                        </div>
                                        <h3 className="enhanced-feature-title">{feature.title}</h3>
                                        <p className="enhanced-feature-description">{feature.description}</p>
                                    </div>
                                ))}
                            </div>
                        </div>
                    </section>

                    {/* Testimonials Section */}
                    <section className="enhanced-testimonials-section">
                        <div className="enhanced-container">
                            <div className="enhanced-section-header">
                                <h2 className="enhanced-section-title">
                                    {t('用户好评如潮')}
                                </h2>
                                <p className="enhanced-section-subtitle">
                                    {t('看看其他用户怎么说')}
                                </p>
                            </div>
                            <div className="enhanced-testimonials-grid">
                                {testimonials.map((testimonial, index) => (
                                    <div key={index} className="enhanced-testimonial-card">
                                        <div className="enhanced-testimonial-header">
                                            <div className="enhanced-testimonial-info">
                                                <div className="enhanced-testimonial-name">{testimonial.name}</div>
                                                <div className="enhanced-testimonial-role">{testimonial.role}</div>
                                            </div>
                                        </div>
                                        <p className="enhanced-testimonial-content">
                                            "{testimonial.content}"
                                        </p>
                                    </div>
                                ))}
                            </div>
                        </div>
                    </section>

                    {/* Final CTA Section */}
                    <section className="enhanced-final-cta-section">
                        <div className="enhanced-container">
                            <h2 className="enhanced-final-cta-title">
                                {t('准备好开始了吗？')}
                            </h2>
                            <p className="enhanced-final-cta-subtitle">
                                {t('加入数万名开发者，体验最专业的AI API网关服务')}
                            </p>
                            <div className="enhanced-final-cta-buttons">
                                <Link to="/console">
                                    <Button
                                        theme="solid"
                                        size="large"
                                        className="enhanced-final-cta-primary"
                                        icon={<IconPlay/>}
                                    >
                                        {t('免费注册账户')}
                                    </Button>
                                </Link>
                            </div>
                        </div>
                    </section>
                </div>
            ) : (
                <div className="overflow-x-hidden w-full">
                    {homePageContent.startsWith('https://') ? (
                        <iframe
                            src={homePageContent}
                            className="w-full h-screen border-none"
                        />
                    ) : (
                        <div className="mt-[60px]" dangerouslySetInnerHTML={{__html: homePageContent}}/>
                    )}
                </div>
            )}
        </div>
    );
};

export default Home;