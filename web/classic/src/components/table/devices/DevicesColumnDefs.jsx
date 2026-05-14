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

import React, { useState } from 'react';
import { Button, Space, Tag, Tooltip } from '@douyinfe/semi-ui';
import { IconCopy, IconChevronDown, IconChevronUp } from '@douyinfe/semi-icons';
import { timestamp2string, showSuccess } from '../../../helpers';

const renderTimestamp = (text) => (text ? timestamp2string(text) : '-');

const renderIdCell = (t) => (text) => {
  if (!text) return '-';
  const masked = text.length > 12 ? text.slice(0, 6) + '****' + text.slice(-6) : text;
  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(text);
      showSuccess(t('已复制到剪贴板'));
    } catch {
      // clipboard API not available
    }
  };
  return (
    <Tooltip content={text} position='top'>
      <span className='cursor-pointer hover:text-blue-500' onClick={handleCopy}>
        {masked}
      </span>
    </Tooltip>
  );
};

const renderActivationCodes = (t) => {
  const ActivationCodeCell = ({ codes }) => {
    const [expanded, setExpanded] = useState(false);
    if (!codes || codes.length === 0) return <span>-</span>;

    const handleCopy = async (text) => {
      try {
        await navigator.clipboard.writeText(text);
        showSuccess(t('已复制到剪贴板'));
      } catch {
        // clipboard API not available
      }
    };

    const visible = expanded ? codes : codes.slice(0, 2);
    const hasMore = codes.length > 2;

    return (
      <div className={expanded ? 'grid grid-cols-2 gap-1' : 'flex items-center gap-1 flex-wrap'}>
        {visible.map((code, idx) => (
          <div key={idx} className='flex items-center gap-1'>
            <Tag color='white' shape='circle' className='!text-xs'>{code}</Tag>
            <Button
              theme='borderless'
              size='small'
              type='tertiary'
              icon={<IconCopy />}
              aria-label='copy activation code'
              onClick={() => handleCopy(code)}
            />
          </div>
        ))}
        {hasMore && (
          <Button
            theme='borderless'
            size='small'
            type='tertiary'
            icon={expanded ? <IconChevronUp /> : <IconChevronDown />}
            onClick={() => setExpanded(!expanded)}
          />
        )}
      </div>
    );
  };
  return (codes) => <ActivationCodeCell codes={codes} />;
};

const renderOperations = (text, record, { setEditingDevice, setShowEditDevice, showDeleteModal, t }) => {
  if (record.DeletedAt !== null) {
    return <></>;
  }
  return (
    <Space>
      <Button
        type='tertiary'
        size='small'
        onClick={() => {
          setEditingDevice(record);
          setShowEditDevice(true);
        }}
      >
        {t('编辑')}
      </Button>
      <Button
        type='danger'
        size='small'
        onClick={() => showDeleteModal(record)}
      >
        {t('删除')}
      </Button>
    </Space>
  );
};

export const getDevicesColumns = ({ t, setEditingDevice, setShowEditDevice, showDeleteModal }) => {
  return [
    { title: 'ID', dataIndex: 'id', width: 80 },
    { title: t('设备名称'), dataIndex: 'name' },
    { title: t('设备 ID'), dataIndex: 'device_id', render: renderIdCell(t) },
    { title: t('状态'), dataIndex: 'status', render: (text) => <Tag shape='circle' color={text === 'active' ? 'green' : 'grey'}>{text === 'active' ? t('激活') : t('未激活')}</Tag> },
    { title: t('公司名称'), dataIndex: 'company_name' },
    { title: t('营业执照'), dataIndex: 'business_license' },
    { title: t('管理员'), dataIndex: 'admin_name' },
    { title: t('电话'), dataIndex: 'phone' },
    {
      title: t('激活码'),
      dataIndex: 'activation_codes',
      render: renderActivationCodes(t),
    },
    { title: t('创建时间'), dataIndex: 'created_time', render: renderTimestamp },
    {
      title: '',
      dataIndex: 'operate',
      fixed: 'right',
      width: 150,
      render: (text, record) => renderOperations(text, record, { setEditingDevice, setShowEditDevice, showDeleteModal, t }),
    },
  ];
};
