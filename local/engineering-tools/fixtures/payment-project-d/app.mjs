import { readFileSync } from 'node:fs';
import { Superso } from 'supersosdk';
const p = JSON.parse(readFileSync(0, 'utf8'));
const app = new Superso({ baseUrl: p.base, apiKey: p.key });
app.auth.tokens.setAccessToken(p.session);
const buy = () => app.payment.purchase({
  accountNo: p.account, referenceId: p.reference, amount: 0.01,
  order: { collection: 'orders', docId: p.order },
});
try {
  const first = await buy();
  if (first.status !== p.outcome || first.hppUrl || first.directPaymentLink) throw new Error();
  if (p.outcome === 'approved') {
    if (!first.transactionId || first.idempotentReplay) throw new Error();
    const repeat = await buy();
    if (!repeat.idempotentReplay || repeat.transactionId !== first.transactionId || repeat.status !== 'approved') throw new Error();
  }
  process.stdout.write('verified');
} catch { process.exitCode = 1; }
