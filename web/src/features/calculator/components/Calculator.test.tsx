import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { http, HttpResponse } from 'msw';
import { describe, expect, it } from 'vitest';
import { operationsFixture, unplacedOperation } from '../../../test/fixtures';
import { server } from '../../../test/server';
import { Calculator } from './Calculator';

function serveOperations(operations = operationsFixture) {
  server.use(http.get('*/api/v1/operations', () => HttpResponse.json({ operations })));
}

/** Answers /v1/evaluate with result and records the expressions sent. */
function serveEvaluate(result: string): string[] {
  const sent: string[] = [];
  server.use(
    http.post('*/api/v1/evaluate', async ({ request }) => {
      const body = (await request.json()) as { expression: string };
      sent.push(body.expression);
      return HttpResponse.json({ result });
    }),
  );
  return sent;
}

async function renderReady() {
  const user = userEvent.setup();
  render(<Calculator />);
  await screen.findByRole('button', { name: '×' });
  return user;
}

const main = () => screen.getByTestId('display-main');
const expression = () => screen.getByTestId('display-expression');

describe('Calculator', () => {
  it('evaluates what is typed on the keypad', async () => {
    serveOperations();
    const sent = serveEvaluate('14');
    const user = await renderReady();

    for (const name of ['2', '+', '3', '×', '4']) {
      await user.click(screen.getByRole('button', { name }));
    }
    expect(main()).toHaveTextContent('2 + 3 × 4');

    await user.click(screen.getByRole('button', { name: 'Equals' }));

    await waitFor(() => expect(main()).toHaveTextContent('14'));
    // Tokens are spaced with CSS, not with text.
    expect(expression()).toHaveTextContent('2+3×4=');
    expect(sent).toEqual(['2 + 3 * 4']);
  });

  it('shows long results shortened, with the exact value kept', async () => {
    serveOperations();
    const exact = '0.6666666666666666666666666666666667';
    const sent = serveEvaluate(exact);
    const user = await renderReady();

    await user.keyboard('2/3{Enter}');
    await waitFor(() => expect(main()).toHaveTextContent('0.66666666667'));
    expect(main()).toHaveAttribute('title', exact);

    await user.keyboard('*3=');
    await waitFor(() => expect(sent).toHaveLength(2));
    expect(sent[1]).toBe(`${exact} * 3`);
  });

  it('shows the error and highlights where it is', async () => {
    serveOperations();
    server.use(
      http.post('*/api/v1/evaluate', () =>
        HttpResponse.json(
          {
            type: 'about:blank',
            title: 'Unprocessable Entity',
            status: 422,
            code: 'division_by_zero',
            detail: 'division by zero',
            position: { start: 0, end: 5 },
          },
          { status: 422, headers: { 'Content-Type': 'application/problem+json' } },
        ),
      ),
    );
    const user = await renderReady();

    await user.keyboard('1/0{Enter}');

    expect(await screen.findByText('Division by zero.')).toBeInTheDocument();
    expect(expression().querySelectorAll('mark')).toHaveLength(3);
  });

  it('reports an unreachable service', async () => {
    serveOperations();
    server.use(http.post('*/api/v1/evaluate', () => HttpResponse.error()));
    const user = await renderReady();

    await user.keyboard('1+1{Enter}');

    expect(
      await screen.findByText('The calculator service is unavailable. Try again.'),
    ).toBeInTheDocument();
  });

  it('negates with the minus key where no operand precedes', async () => {
    serveOperations();
    const sent = serveEvaluate('-6');
    const user = await renderReady();

    await user.keyboard('2*-3{Enter}');

    await waitFor(() => expect(main()).toHaveTextContent('-6'));
    expect(sent).toEqual(['2 * - 3']);
  });

  it('offers a retry when the operations cannot be loaded', async () => {
    serveOperations();
    // Handlers added later take precedence: the first request fails.
    server.use(http.get('*/api/v1/operations', () => HttpResponse.error(), { once: true }));
    const user = userEvent.setup();
    render(<Calculator />);

    await user.click(await screen.findByRole('button', { name: 'Retry' }));

    expect(await screen.findByRole('button', { name: '×' })).toBeEnabled();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('accepts no input until the operations are loaded, and retries with Enter', async () => {
    serveOperations();
    server.use(http.get('*/api/v1/operations', () => HttpResponse.error(), { once: true }));
    const user = userEvent.setup();
    render(<Calculator />);
    const retry = await screen.findByRole('button', { name: 'Retry' });

    // Typing must not build an expression with the operators left out.
    await user.keyboard('1+2');
    expect(main()).toHaveTextContent('0');
    expect(screen.getByRole('button', { name: '1' })).toBeDisabled();

    retry.focus();
    await user.keyboard('{Enter}');

    expect(await screen.findByRole('button', { name: '×' })).toBeEnabled();
  });

  it('shows the exact value on request', async () => {
    serveOperations();
    const exact = '0.6666666666666666666666666666666667';
    serveEvaluate(exact);
    const user = await renderReady();
    await user.keyboard('2/3{Enter}');

    const toggle = await screen.findByRole('button', { name: 'Show exact value' });
    toggle.focus();
    await user.keyboard('{Enter}');
    expect(main()).toHaveTextContent(exact);

    await user.click(screen.getByRole('button', { name: 'Show rounded value' }));
    expect(main()).toHaveTextContent('0.66666666667');
  });

  it('shows operations the layout does not place under "More functions"', async () => {
    serveOperations([...operationsFixture, unplacedOperation]);
    const sent = serveEvaluate('3');
    const user = await renderReady();

    await user.click(screen.getByText('More functions'));
    await user.click(screen.getByRole('button', { name: '∛' }));
    await user.keyboard('27{Enter}');

    await waitFor(() => expect(sent).toEqual(['cbrt ( 27 )']));
  });

  it('has no "More functions" panel when the keypad places every operation', async () => {
    serveOperations();
    await renderReady();
    expect(screen.queryByText('More functions')).not.toBeInTheDocument();
  });

  it('enters square roots, powers and percentages from the keypad and keyboard', async () => {
    serveOperations();
    const sent = serveEvaluate('16.08');
    const user = await renderReady();

    await user.click(screen.getByRole('button', { name: '√' }));
    await user.keyboard('16)^2+8%');
    expect(main()).toHaveTextContent('√ ( 16 ) ^ 2 + 8 %');

    await user.keyboard('{Enter}');

    await waitFor(() => expect(main()).toHaveTextContent('16.08'));
    expect(sent).toEqual(['sqrt ( 16 ) ^ 2 + 8 %']);
  });
});
