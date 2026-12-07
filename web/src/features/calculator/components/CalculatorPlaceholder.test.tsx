import { render, screen } from '@testing-library/react';
import { http, HttpResponse } from 'msw';
import { describe, expect, it } from 'vitest';
import { server } from '../../../test/server';
import { CalculatorPlaceholder } from './CalculatorPlaceholder';

describe('CalculatorPlaceholder', () => {
  it('shows the service as connected when /healthz answers ok', async () => {
    server.use(http.get('*/api/healthz', () => HttpResponse.json({ status: 'ok' })));

    render(<CalculatorPlaceholder />);

    expect(await screen.findByText('Service connected')).toBeInTheDocument();
  });

  it('shows the service as unavailable when the request fails', async () => {
    server.use(http.get('*/api/healthz', () => HttpResponse.error()));

    render(<CalculatorPlaceholder />);

    expect(await screen.findByText('Service unavailable')).toBeInTheDocument();
  });
});
