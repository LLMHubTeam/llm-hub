import React from 'react';
import { Button } from '@douyinfe/semi-ui';

const UsersActions = ({ setShowAddUser, t }) => {
  // Add new user
  const handleAddUser = () => {
    setShowAddUser(true);
  };

  return (
    <div className='flex gap-2 w-full md:w-auto order-2 md:order-1'>
      <Button 
        type='primary' 
        theme='solid' 
        className='flex-1 md:flex-initial shadow-sm hover:shadow transition-shadow w-full md:w-auto' 
        onClick={handleAddUser} 
        size='small'
      >
        {t('添加用户')}
      </Button>
    </div>
  );
};

export default UsersActions;
