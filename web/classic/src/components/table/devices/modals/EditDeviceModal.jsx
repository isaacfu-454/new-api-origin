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

import React, { useEffect, useState, useRef } from 'react';
import { useTranslation } from 'react-i18next';
import { API, showError, showSuccess } from '../../../../helpers';
import { useIsMobile } from '../../../../hooks/common/useIsMobile';
import {
  Button, SideSheet, Space, Spin, Typography, Card, Tag, Form, Avatar, Row, Col, Popconfirm,
} from '@douyinfe/semi-ui';
import { IconSave, IconClose, IconDesktop, IconDelete } from '@douyinfe/semi-icons';

const { Text, Title } = Typography;

const EditDeviceModal = (props) => {
  const { t } = useTranslation();
  const deviceId = props.editingDevice.id;
  const [loading, setLoading] = useState(true);
  const isMobile = useIsMobile();
  const formApiRef = useRef(null);
  const [inputs, setInputs] = useState(null);
  const [activations, setActivations] = useState([]);

  const getInitValues = () => ({
    name: '',
    deviceId: '',
    companyName: '',
    businessLicense: '',
    adminName: '',
    phone: '',
  });

  const handleCancel = () => props.handleClose();

  const fetchActivations = async () => {
    try {
      const res = await API.get(`/api/admin/device-activations/${deviceId}`);
      if (res.data.success) {
        setActivations(res.data.data || []);
      }
    } catch {
      // activations fetch failed, non-critical
    }
  };

  const loadDevice = async () => {
    setLoading(true);
    const res = await API.get(`/api/admin/devices/${deviceId}`);
    const { success, message, data } = res.data;
    if (success) {
      setInputs({ ...getInitValues(), ...data, deviceId: data.device_id, companyName: data.company_name, businessLicense: data.business_license, adminName: data.admin_name });
    } else {
      showError(message);
    }
    await fetchActivations();
    setLoading(false);
  };

  useEffect(() => {
    if (inputs && formApiRef.current) {
      formApiRef.current.setValues(inputs);
    }
  }, [inputs]);

  useEffect(() => {
    if (deviceId) loadDevice();
  }, [props.editingDevice.id]);

  const submit = async (values) => {
    setLoading(true);
    const payload = {
      name: values.name,
      deviceId: values.deviceId,
      companyName: values.companyName,
      businessLicense: values.businessLicense,
      adminName: values.adminName,
      phone: values.phone,
    };
    const res = await API.put(`/api/admin/devices/${deviceId}`, payload);
    const { success, message } = res.data;
    if (success) {
      showSuccess(t('设备信息更新成功！'));
      props.refresh();
      props.handleClose();
    } else {
      showError(message);
    }
    setLoading(false);
  };

  const handleDeleteBinding = async (activationId) => {
    try {
      const res = await API.delete(`/api/admin/device-activations/${deviceId}/${activationId}`);
      if (res.data.success) {
        showSuccess(t('激活码解绑成功！'));
        await fetchActivations();
        props.refresh();
      } else {
        showError(res.data.message);
      }
    } catch {
      showError(t('解绑失败'));
    }
  };

  const statusText = inputs?.status === 'active' ? t('激活') : t('未激活');
  const statusColor = inputs?.status === 'active' ? 'green' : 'grey';

  return (
    <SideSheet
      placement='right'
      title={
        <Space>
          <Tag color='blue' shape='circle'>{t('编辑')}</Tag>
          <Title heading={4} className='m-0'>{t('编辑设备')}</Title>
        </Space>
      }
      bodyStyle={{ padding: 0 }}
      visible={props.visible}
      width={isMobile ? '100%' : 600}
      footer={
        <div className='flex justify-end bg-white'>
          <Space>
            <Button theme='solid' onClick={() => formApiRef.current?.submitForm()} icon={<IconSave />} loading={loading}>
              {t('提交')}
            </Button>
            <Button theme='light' type='primary' onClick={handleCancel} icon={<IconClose />}>
              {t('取消')}
            </Button>
          </Space>
        </div>
      }
      closeIcon={null}
      onCancel={handleCancel}
    >
      <Spin spinning={loading}>
        <Form
          initValues={getInitValues()}
          getFormApi={(api) => (formApiRef.current = api)}
          onSubmit={submit}
        >
          <div className='p-2 space-y-3'>
            <Card className='!rounded-2xl shadow-sm border-0'>
              <div className='flex items-center mb-2'>
                <Avatar size='small' color='blue' className='mr-2 shadow-md'>
                  <IconDesktop size={16} />
                </Avatar>
                <div>
                  <Text className='text-lg font-medium'>{t('设备信息')}</Text>
                  <div className='text-xs text-gray-600'>{t('修改设备信息')}</div>
                </div>
              </div>
              <Row gutter={12}>
                <Col span={24}>
                  <Form.Input field='name' label={t('设备名称')} placeholder={t('请输入设备名称')} rules={[{ required: true, message: t('请输入设备名称') }]} showClear />
                </Col>
                <Col span={24}>
                  <Form.Input field='deviceId' label={t('设备 ID')} placeholder={t('请输入设备唯一标识')} rules={[{ required: true, message: t('请输入设备 ID') }]} showClear />
                </Col>
                <Col span={24}>
                  <div className='mb-4'>
                    <Text className='text-sm font-medium'>{t('状态')}</Text>
                    <div className='mt-1'>
                      <Tag shape='circle' color={statusColor}>{statusText}</Tag>
                      <Text className='text-xs text-gray-400 ml-2'>{t('状态由激活码绑定自动计算')}</Text>
                    </div>
                  </div>
                </Col>
                <Col span={24}>
                  <Form.Input field='companyName' label={t('公司名称')} placeholder={t('请输入公司名称')} showClear />
                </Col>
                <Col span={24}>
                  <Form.Input field='businessLicense' label={t('营业执照')} placeholder={t('请输入营业执照号')} showClear />
                </Col>
                <Col span={24}>
                  <Form.Input field='adminName' label={t('管理员')} placeholder={t('请输入管理员姓名')} showClear />
                </Col>
                <Col span={24}>
                  <Form.Input field='phone' label={t('电话')} placeholder={t('请输入联系电话')} showClear />
                </Col>
              </Row>
            </Card>

            <Card className='!rounded-2xl shadow-sm border-0'>
              <div className='flex items-center justify-between mb-2'>
                <div className='flex items-center'>
                  <Avatar size='small' color='green' className='mr-2 shadow-md'>
                    <IconDesktop size={16} />
                  </Avatar>
                  <div>
                    <Text className='text-lg font-medium'>{t('激活码绑定')}</Text>
                    <div className='text-xs text-gray-600'>{t('管理设备激活码绑定')}</div>
                  </div>
                </div>
              </div>
              {activations.length > 0 ? (
                <div className='space-y-2 mb-3'>
                  {activations.map((a) => (
                    <div key={a.id} className='flex items-center justify-between bg-gray-50 rounded-lg px-3 py-2'>
                      <div className='flex items-center gap-2'>
                        <Tag color='white' shape='circle' className='!text-xs'>{a.activation_code}</Tag>
                      </div>
                      <Popconfirm
                        position="leftTop"
                        title={t('确认解绑')}
                        content={t('确定要解绑该激活码吗？')}
                        onConfirm={() => handleDeleteBinding(a.id)}
                        getPopupContainer={() => document.body}
                      >
                        <Button
                          type='danger'
                          size='small'
                          theme='borderless'
                          icon={<IconDelete />}
                        />
                      </Popconfirm>
                    </div>
                  ))}
                </div>
              ) : (
                <div className='text-center text-gray-400 py-3 mb-3'>{t('暂无激活码绑定')}</div>
              )}
            </Card>
          </div>
        </Form>
      </Spin>
    </SideSheet>
  );
};

export default EditDeviceModal;
