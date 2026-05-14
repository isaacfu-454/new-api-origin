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

import React from 'react';
import { Modal } from '@douyinfe/semi-ui';

const DeleteDeviceModal = ({ visible, onCancel, device, devices, activePage, refresh, deleteDevice, t }) => {
  const handleConfirm = async () => {
    if (!device) return;
    const success = await deleteDevice(device.id);
    if (success) {
      await refresh();
      setTimeout(() => {
        if (devices.length === 0 && activePage > 1) {
          refresh(activePage - 1);
        }
      }, 100);
      onCancel();
    }
  };

  const deviceLabel = device ? (device.name || device.device_id || String(device.id)) : '';

  return (
    <Modal
      title={t('确认删除此设备？')}
      visible={visible}
      onCancel={onCancel}
      onOk={handleConfirm}
      type='danger'
    >
      {t('此操作不可撤销，设备 "' + deviceLabel + '" 将被删除。')}
    </Modal>
  );
};

export default DeleteDeviceModal;
