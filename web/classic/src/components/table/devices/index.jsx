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
import DevicesTable from './DevicesTable';
import DevicesActions from './DevicesActions';
import DevicesFilters from './DevicesFilters';
import AddDeviceModal from './modals/AddDeviceModal';
import EditDeviceModal from './modals/EditDeviceModal';
import { useDevicesData } from '../../../hooks/devices/useDevicesData';
import { useIsMobile } from '../../../hooks/common/useIsMobile';
import { createCardProPagination } from '../../../helpers/utils';

const DevicesPage = () => {
  const devicesData = useDevicesData();
  const isMobile = useIsMobile();

  const {
    showAddDevice, showEditDevice, editingDevice,
    setShowAddDevice, closeAddDevice, closeEditDevice, refresh,
    formInitValues, setFormApi, searchDevices, loadDevices,
    activePage, pageSize, loading, searching,
    compactMode, setCompactMode, t,
  } = devicesData;

  return (
    <>
      <AddDeviceModal refresh={refresh} visible={showAddDevice} handleClose={closeAddDevice} />
      <EditDeviceModal refresh={refresh} visible={showEditDevice} handleClose={closeEditDevice} editingDevice={editingDevice} />

      <CardPro
        type='type1'
        actionsArea={
          <div className='flex flex-col md:flex-row justify-between items-center gap-2 w-full'>
            <DevicesActions setShowAddDevice={setShowAddDevice} t={t} />
            <DevicesFilters
              formInitValues={formInitValues}
              setFormApi={setFormApi}
              searchDevices={searchDevices}
              loadDevices={loadDevices}
              activePage={activePage}
              pageSize={pageSize}
              loading={loading}
              searching={searching}
              t={t}
            />
          </div>
        }
        paginationArea={createCardProPagination({
          currentPage: devicesData.activePage,
          pageSize: devicesData.pageSize,
          total: devicesData.deviceCount,
          onPageChange: devicesData.handlePageChange,
          onPageSizeChange: devicesData.handlePageSizeChange,
          isMobile: isMobile,
          t: devicesData.t,
        })}
        t={devicesData.t}
      >
        <DevicesTable {...devicesData} />
      </CardPro>
    </>
  );
};

export default DevicesPage;
