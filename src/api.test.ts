import { afterEach, describe, expect, it, vi } from 'vitest';
import { api } from './api';

function mockFetch(status: number, body: unknown) {
  const fn = vi.fn().mockResolvedValue({
    ok: status >= 200 && status < 300,
    status,
    statusText: 'error',
    json: async () => body
  });
  vi.stubGlobal('fetch', fn);
  return fn;
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('api', () => {
  it('loads the dashboard from the default backend', async () => {
    const fetchMock = mockFetch(200, { vms: [], volumes: [], networks: [], hosts: [], alerts: [] });
    const data = await api.dashboard();
    expect(fetchMock).toHaveBeenCalledWith('http://localhost:8080/api/v1/dashboard', expect.anything());
    expect(data.vms).toEqual([]);
  });

  it('posts the power action as json', async () => {
    const fetchMock = mockFetch(200, { id: 'vm-1', status: 'stopped' });
    const vm = await api.power('vm-1', 'stop');
    const [url, options] = fetchMock.mock.calls[0];
    expect(url).toBe('http://localhost:8080/api/v1/vms/vm-1/power');
    expect(options.method).toBe('POST');
    expect(JSON.parse(options.body)).toEqual({ action: 'stop' });
    expect(vm.status).toBe('stopped');
  });

  it('sends the target host when migrating', async () => {
    const fetchMock = mockFetch(200, { id: 'vm-1', host: 'kvm-host-01' });
    await api.migrate('vm-1', 'kvm-host-01');
    expect(JSON.parse(fetchMock.mock.calls[0][1].body)).toEqual({ host: 'kvm-host-01' });
  });

  it('throws the error message from the backend', async () => {
    mockFetch(400, { error: 'new size must be greater than current size' });
    await expect(api.expandVolume('vol-2', 1)).rejects.toThrow('new size must be greater than current size');
  });
});
