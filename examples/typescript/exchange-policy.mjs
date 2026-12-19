// SPDX-License-Identifier: MIT
/** Safe offline example: policies and exact fee allocation; no node, custody, signing or funds. */
import{Amount,ExchangePolicy,ConfirmationPolicy,allocateNetworkFee}from'@mercatura/sdk';
const exchange=new ExchangePolicy(),settlement=new ConfirmationPolicy(),members=[{operationId:'order-a',units:40n},{operationId:'order-b',units:60n}],allocated=allocateNetworkFee(new Amount(7n),members);
console.log(JSON.stringify({exchangeConfirmations:exchange.depositConfirmations,requiredConfirmations:settlement.required(new Amount(1234n)),zeroConfirmationSettlement:false,networkFeeBaseUnits:'7',allocatedBaseUnits:Object.fromEntries([...allocated].map(([id,amount])=>[id,amount.units.toString()])),financialAuthorization:false}));
// MercaWeave can reduce signatures for eligible shared authorization. Actual
// input structure determines size/fee/congestion benefits; savings are not
// universal. Keep custody, distribution, retirement and recovery evidence.
// Configure policies explicitly; Standard PQ remains the separate-authorization
// alternative. A policy or notification never grants permission to spend.
