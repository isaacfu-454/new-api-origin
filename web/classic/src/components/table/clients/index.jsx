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
import CardPro from '../../common/ui/CardPro';
import ClientsTable from './ClientsTable';
import ClientsActions from './ClientsActions';
import ClientsFilters from './ClientsFilters';
import AddClientModal from './modals/AddClientModal';
import EditClientModal from './modals/EditClientModal';
import { useClientsData } from '../../../hooks/clients/useClientsData';
import { useIsMobile } from '../../../hooks/common/useIsMobile';
import { createCardProPagination } from '../../../helpers/utils';

const ClientsPage = () => {
  const clientsData = useClientsData();
  const isMobile = useIsMobile();

  const {
    showAddClient, showEditClient, editingClient,
    setShowAddClient, closeAddClient, closeEditClient, refresh,
    formInitValues, setFormApi, searchClients, loadClients,
    activePage, pageSize, loading, searching,
    compactMode, setCompactMode, t,
  } = clientsData;

  return (
    <>
      <AddClientModal refresh={refresh} visible={showAddClient} handleClose={closeAddClient} />
      <EditClientModal refresh={refresh} visible={showEditClient} handleClose={closeEditClient} editingClient={editingClient} />

      <CardPro
        type='type1'
        actionsArea={
          <div className='flex flex-col md:flex-row justify-between items-center gap-2 w-full'>
            <ClientsActions setShowAddClient={setShowAddClient} t={t} />
            <ClientsFilters
              formInitValues={formInitValues}
              setFormApi={setFormApi}
              searchClients={searchClients}
              loadClients={loadClients}
              activePage={activePage}
              pageSize={pageSize}
              loading={loading}
              searching={searching}
              t={t}
            />
          </div>
        }
        paginationArea={createCardProPagination({
          currentPage: clientsData.activePage,
          pageSize: clientsData.pageSize,
          total: clientsData.clientCount,
          onPageChange: clientsData.handlePageChange,
          onPageSizeChange: clientsData.handlePageSizeChange,
          isMobile: isMobile,
          t: clientsData.t,
        })}
        t={clientsData.t}
      >
        <ClientsTable {...clientsData} />
      </CardPro>
    </>
  );
};

export default ClientsPage;
