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

const DeleteClientModal = ({ visible, onCancel, client, clients, activePage, refresh, deleteClient, t }) => {
  const handleConfirm = async () => {
    if (!client) return;
    const success = await deleteClient(client.id);
    if (success) {
      await refresh();
      setTimeout(() => {
        if (clients.length === 0 && activePage > 1) {
          refresh(activePage - 1);
        }
      }, 100);
      onCancel();
    }
  };

  const clientLabel = client ? (client.software_id || String(client.id)) : '';

  return (
    <Modal
      title={t('确认删除此客户端？')}
      visible={visible}
      onCancel={onCancel}
      onOk={handleConfirm}
      type='danger'
    >
      {t('此操作不可撤销，客户端 "' + clientLabel + '" 将被删除。')}
    </Modal>
  );
};

export default DeleteClientModal;
