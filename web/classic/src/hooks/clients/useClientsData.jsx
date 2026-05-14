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

export const useClientsData = () => {
  const { t } = useTranslation();
  const [compactMode, setCompactMode] = useTableCompactMode('clients');

  const [clients, setClients] = useState([]);
  const [loading, setLoading] = useState(true);
  const [activePage, setActivePage] = useState(1);
  const [pageSize, setPageSize] = useState(ITEMS_PER_PAGE);
  const [searching, setSearching] = useState(false);
  const [clientCount, setClientCount] = useState(0);

  const [showAddClient, setShowAddClient] = useState(false);
  const [showEditClient, setShowEditClient] = useState(false);
  const [editingClient, setEditingClient] = useState({ id: undefined });

  const formInitValues = {
    searchSoftwareId: '',
    searchCompanyName: '',
  };

  const [formApi, setFormApi] = useState(null);

  const getFormValues = () => {
    const formValues = formApi ? formApi.getValues() : {};
    return {
      searchSoftwareId: formValues.searchSoftwareId || '',
      searchCompanyName: formValues.searchCompanyName || '',
    };
  };

  const setClientFormat = (clients) => {
    for (let i = 0; i < clients.length; i++) {
      clients[i].key = clients[i].id;
    }
    setClients(clients);
  };

  const loadClients = async (startIdx, pageSize) => {
    setLoading(true);
    const res = await API.get(`/api/admin/clients/?p=${startIdx}&page_size=${pageSize}`);
    const { success, message, data } = res.data;
    if (success) {
      setActivePage(data.page);
      setClientCount(data.total);
      setClientFormat(data.items);
    } else {
      showError(message);
    }
    setLoading(false);
  };

  const searchClients = async (startIdx, pageSize, searchSoftwareId = null, searchCompanyName = null) => {
    if (searchSoftwareId === null || searchCompanyName === null) {
      const formValues = getFormValues();
      searchSoftwareId = formValues.searchSoftwareId;
      searchCompanyName = formValues.searchCompanyName;
    }

    if (searchSoftwareId === '' && searchCompanyName === '') {
      await loadClients(startIdx, pageSize);
      return;
    }

    setSearching(true);
    const params = new URLSearchParams();
    if (searchSoftwareId) params.set('software_id', searchSoftwareId);
    if (searchCompanyName) params.set('company_name', searchCompanyName);
    params.set('p', startIdx + '');
    params.set('page_size', pageSize + '');

    const res = await API.get(`/api/admin/clients/search?${params.toString()}`);
    const { success, message, data } = res.data;
    if (success) {
      setActivePage(data.page);
      setClientCount(data.total);
      setClientFormat(data.items);
    } else {
      showError(message);
    }
    setSearching(false);
  };

  const deleteClient = async (clientId) => {
    const res = await API.delete(`/api/admin/clients/${clientId}`);
    const { success, message } = res.data;
    if (success) {
      showSuccess(t('客户端已删除'));
      return true;
    } else {
      showError(message);
      return false;
    }
  };

  const handlePageChange = (page) => {
    setActivePage(page);
    const { searchSoftwareId, searchCompanyName } = getFormValues();
    if (searchSoftwareId === '' && searchCompanyName === '') {
      loadClients(page, pageSize).then();
    } else {
      searchClients(page, pageSize, searchSoftwareId, searchCompanyName).then();
    }
  };

  const handlePageSizeChange = async (size) => {
    localStorage.setItem('page-size', size + '');
    setPageSize(size);
    setActivePage(1);
    loadClients(1, size).then().catch((reason) => { showError(reason); });
  };

  const handleRow = (record, index) => {
    if (record.DeletedAt !== null) {
      return { style: { background: 'var(--semi-color-disabled-border)' } };
    }
    return {};
  };

  const refresh = async (page = activePage) => {
    const { searchSoftwareId, searchCompanyName } = getFormValues();
    if (searchSoftwareId === '' && searchCompanyName === '') {
      await loadClients(page, pageSize);
    } else {
      await searchClients(page, pageSize, searchSoftwareId, searchCompanyName);
    }
  };

  const closeAddClient = () => { setShowAddClient(false); };
  const closeEditClient = () => {
    setShowEditClient(false);
    setEditingClient({ id: undefined });
  };

  useEffect(() => {
    loadClients(0, pageSize).then().catch((reason) => { showError(reason); });
  }, []);

  return {
    clients, loading, activePage, pageSize, clientCount, searching,
    showAddClient, showEditClient, editingClient,
    setShowAddClient, setShowEditClient, setEditingClient,
    formInitValues, formApi, setFormApi,
    compactMode, setCompactMode,
    loadClients, searchClients, deleteClient,
    handlePageChange, handlePageSizeChange, handleRow, refresh,
    closeAddClient, closeEditClient, getFormValues,
    t,
  };
};
