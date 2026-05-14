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

import { useState, useEffect } from 'react';
import { useTranslation } from 'react-i18next';
import { API, showError, showSuccess } from '../../helpers';
import { ITEMS_PER_PAGE } from '../../constants';
import { useTableCompactMode } from '../common/useTableCompactMode';

export const useDevicesData = () => {
  const { t } = useTranslation();
  const [compactMode, setCompactMode] = useTableCompactMode('devices');

  const [devices, setDevices] = useState([]);
  const [loading, setLoading] = useState(true);
  const [activePage, setActivePage] = useState(1);
  const [pageSize, setPageSize] = useState(ITEMS_PER_PAGE);
  const [searching, setSearching] = useState(false);
  const [deviceCount, setDeviceCount] = useState(0);

  const [showAddDevice, setShowAddDevice] = useState(false);
  const [showEditDevice, setShowEditDevice] = useState(false);
  const [editingDevice, setEditingDevice] = useState({ id: undefined });

  const formInitValues = {
    searchName: '',
    searchDeviceId: '',
    searchCompanyName: '',
  };

  const [formApi, setFormApi] = useState(null);

  const getFormValues = () => {
    const formValues = formApi ? formApi.getValues() : {};
    return {
      searchName: formValues.searchName || '',
      searchDeviceId: formValues.searchDeviceId || '',
      searchCompanyName: formValues.searchCompanyName || '',
    };
  };

  const setDeviceFormat = (devices) => {
    for (let i = 0; i < devices.length; i++) {
      devices[i].key = devices[i].id;
    }
    setDevices(devices);
  };

  const loadDevices = async (startIdx, pageSize) => {
    setLoading(true);
    const res = await API.get(`/api/admin/devices/?p=${startIdx}&page_size=${pageSize}`);
    const { success, message, data } = res.data;
    if (success) {
      setActivePage(data.page);
      setDeviceCount(data.total);
      setDeviceFormat(data.items);
    } else {
      showError(message);
    }
    setLoading(false);
  };

  const searchDevices = async (startIdx, pageSize, searchName = null, searchDeviceId = null, searchCompanyName = null) => {
    if (searchName === null || searchDeviceId === null || searchCompanyName === null) {
      const formValues = getFormValues();
      searchName = formValues.searchName;
      searchDeviceId = formValues.searchDeviceId;
      searchCompanyName = formValues.searchCompanyName;
    }

    if (searchName === '' && searchDeviceId === '' && searchCompanyName === '') {
      await loadDevices(startIdx, pageSize);
      return;
    }

    setSearching(true);
    const params = new URLSearchParams();
    if (searchName) params.set('name', searchName);
    if (searchDeviceId) params.set('device_id', searchDeviceId);
    if (searchCompanyName) params.set('company_name', searchCompanyName);
    params.set('p', startIdx + '');
    params.set('page_size', pageSize + '');

    const res = await API.get(`/api/admin/devices/search?${params.toString()}`);
    const { success, message, data } = res.data;
    if (success) {
      setActivePage(data.page);
      setDeviceCount(data.total);
      setDeviceFormat(data.items);
    } else {
      showError(message);
    }
    setSearching(false);
  };

  const deleteDevice = async (deviceId) => {
    const res = await API.delete(`/api/admin/devices/${deviceId}`);
    const { success, message } = res.data;
    if (success) {
      showSuccess(t('设备已删除'));
      return true;
    } else {
      showError(message);
      return false;
    }
  };

  const handlePageChange = (page) => {
    setActivePage(page);
    const { searchName, searchDeviceId, searchCompanyName } = getFormValues();
    if (searchName === '' && searchDeviceId === '' && searchCompanyName === '') {
      loadDevices(page, pageSize).then();
    } else {
      searchDevices(page, pageSize, searchName, searchDeviceId, searchCompanyName).then();
    }
  };

  const handlePageSizeChange = async (size) => {
    localStorage.setItem('page-size', size + '');
    setPageSize(size);
    setActivePage(1);
    loadDevices(1, size).then().catch((reason) => { showError(reason); });
  };

  const handleRow = (record, index) => {
    if (record.DeletedAt !== null) {
      return { style: { background: 'var(--semi-color-disabled-border)' } };
    }
    return {};
  };

  const refresh = async (page = activePage) => {
    const { searchName, searchDeviceId, searchCompanyName } = getFormValues();
    if (searchName === '' && searchDeviceId === '' && searchCompanyName === '') {
      await loadDevices(page, pageSize);
    } else {
      await searchDevices(page, pageSize, searchName, searchDeviceId, searchCompanyName);
    }
  };

  const closeAddDevice = () => { setShowAddDevice(false); };
  const closeEditDevice = () => {
    setShowEditDevice(false);
    setEditingDevice({ id: undefined });
  };

  useEffect(() => {
    loadDevices(0, pageSize).then().catch((reason) => { showError(reason); });
  }, []);

  return {
    devices, loading, activePage, pageSize, deviceCount, searching,
    showAddDevice, showEditDevice, editingDevice,
    setShowAddDevice, setShowEditDevice, setEditingDevice,
    formInitValues, formApi, setFormApi,
    compactMode, setCompactMode,
    loadDevices, searchDevices, deleteDevice,
    handlePageChange, handlePageSizeChange, handleRow, refresh,
    closeAddDevice, closeEditDevice, getFormValues,
    t,
  };
};
