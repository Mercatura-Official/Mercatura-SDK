// SPDX-License-Identifier: MIT
/** Import-safe typed functions. Calling a mutation requires established authority. */
import {EncryptedWallet, WalletSynchronizer, GroupManager, GroupAddressManager,
  AddressManager, createBackup, type NativeLibrary, type NetworkParameters,
  type CoreBlockchainProvider, type SubmissionJournal} from '@mercatura/sdk';

export async function createOwnedWallet(filename: string, network: NetworkParameters,
  password: Uint8Array, native: NativeLibrary) {
  // The caller explicitly chooses a new private path and protects its password.
  const wallet = await EncryptedWallet.create(filename, network, password, {native});
  try {
    await wallet.unlock(password);
    const receiving = await new AddressManager(wallet.database, {wallet})
      .allocate('initial.receiving', {account: 0, branch: 0});
    return {wallet, receiving}; // caller now owns wallet.close()
  } catch (error) { wallet.close(); throw error; }
}

export async function observeOneStep(wallet: EncryptedWallet,
  provider: CoreBlockchainProvider, signal: AbortSignal) {
  const monitor = new WalletSynchronizer(wallet.database, provider);
  const progress = await monitor.step({signal});
  return {progress, balances: await monitor.balances({signal})};
  // Do not replace null availability with zero or loop without an application budget.
}

export async function issueOwnedGroup(wallet: EncryptedWallet, operation: string) {
  const groups = new GroupManager(wallet.database, {wallet});
  const group = await groups.create(operation + '.group', {purpose: 0, authorize: true});
  const receiving = await new GroupAddressManager(groups).allocate(
    operation + '.receiving', group, {authorize: true});
  return {groups, group, receiving};
}

export async function preserveOwnedBackup(wallet: EncryptedWallet, journal: SubmissionJournal,
  destination: string, password: Uint8Array) {
  return await createBackup(wallet, destination, password, {journal, authorize: true});
}

// No signing/broadcast occurs here. MercaWeave shared authorization is appropriate
// only for eligible inputs within approved custody. Size, fee, storage and congestion
// savings depend on actual structure. Configure policies and preserve namespace,
// distribution, retirement, backup and recovery evidence. Standard PQ remains the
// separate-authorization alternative. Recovery holds survive password authentication.
