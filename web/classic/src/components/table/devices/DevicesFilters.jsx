/*
Copyright (C) 2025 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/

import React, { useRef } from 'react';
import { Form, Button } from '@douyinfe/semi-ui';
import { IconSearch } from '@douyinfe/semi-icons';

const DevicesFilters = ({ formInitValues, setFormApi, searchDevices, loadDevices, activePage, pageSize, loading, searching, t }) => {
  const formApiRef = useRef(null);

  const handleReset = () => {
    if (!formApiRef.current) return;
    formApiRef.current.reset();
    setTimeout(() => { loadDevices(1, pageSize); }, 100);
  };

  return (
    <Form
      initValues={formInitValues}
      getFormApi={(api) => { setFormApi(api); formApiRef.current = api; }}
      onSubmit={() => { searchDevices(1, pageSize); }}
      allowEmpty={true}
      autoComplete='off'
      layout='horizontal'
      trigger='change'
      stopValidateWithError={false}
      className='w-full md:w-auto order-1 md:order-2'
    >
      <div className='flex flex-col md:flex-row items-center gap-2 w-full md:w-auto'>
        <div className='relative w-full md:w-48'>
          <Form.Input field='searchName' prefix={<IconSearch />} placeholder={t('设备名称')} showClear pure size='small' />
        </div>
        <div className='relative w-full md:w-48'>
          <Form.Input field='searchDeviceId' placeholder={t('设备 ID')} showClear pure size='small' />
        </div>
        <div className='relative w-full md:w-48'>
          <Form.Input field='searchCompanyName' placeholder={t('公司名称')} showClear pure size='small' />
        </div>
        <div className='flex gap-2 w-full md:w-auto'>
          <Button type='tertiary' htmlType='submit' loading={loading || searching} className='flex-1 md:flex-initial md:w-auto' size='small'>
            {t('查询')}
          </Button>
          <Button type='tertiary' onClick={handleReset} className='flex-1 md:flex-initial md:w-auto' size='small'>
            {t('重置')}
          </Button>
        </div>
      </div>
    </Form>
  );
};

export default DevicesFilters;
