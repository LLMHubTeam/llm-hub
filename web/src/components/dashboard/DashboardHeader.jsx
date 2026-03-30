import React from 'react';
import { Button } from '@douyinfe/semi-ui';
import { RefreshCw, Search } from 'lucide-react';

const DashboardHeader = ({
  getGreeting,
  greetingVisible,
  showSearchModal,
  refresh,
  loading,
  t,
}) => {
  return (
    <div className='flex items-center justify-between mb-6 pb-4 border-b border-gray-100'>
      <div className='flex flex-col gap-1'>
        <h2
          className='text-2xl font-bold text-gray-800 tracking-tight transition-opacity duration-1000 ease-in-out'
          style={{ opacity: greetingVisible ? 1 : 0 }}
        >
          {getGreeting}
        </h2>
        <p className='text-sm text-gray-400'>
          {t('欢迎回来，这里是您的 LLM Hub 专属数据大盘')}
        </p>
      </div>
      <div className='flex items-center gap-3'>
        <Button
          type='secondary'
          theme='borderless'
          icon={<Search size={18} className='text-gray-500 hover:text-gray-900 transition-colors' />}
          onClick={showSearchModal}
          className='hover:bg-gray-50 transition-colors !rounded-md'
          style={{ height: '36px', width: '36px', display: 'flex', alignItems: 'center', justifyContent: 'center' }}
        />
        <Button
          type='secondary'
          theme='borderless'
          icon={<RefreshCw size={18} className={`text-gray-500 hover:text-gray-900 transition-all ${loading ? 'animate-spin' : ''}`} />}
          onClick={refresh}
          loading={loading}
          className='hover:bg-gray-50 transition-colors !rounded-md'
          style={{ height: '36px', width: '36px', display: 'flex', alignItems: 'center', justifyContent: 'center' }}
        />
      </div>
    </div>
  );
};

export default DashboardHeader;
