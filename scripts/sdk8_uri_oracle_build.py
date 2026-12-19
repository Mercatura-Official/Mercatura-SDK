#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Build a test-only QtCore adapter around exact pinned Core URI parse functions."""
import hashlib
import json
from pathlib import Path
import shlex
import subprocess

ROOT=Path(__file__).resolve().parents[1];CORE=ROOT.parent/'mercatura'
OUT=ROOT/'.qualification/sdk8/uri';PIN='a2e485bfa85c621a9dbace3e6a587544ac3fafdd'


def source(name):
    raw=subprocess.check_output(['git','show',PIN+':'+name],cwd=CORE)
    assert raw==(CORE/name).read_bytes()
    return raw.decode()


def build():
    OUT.mkdir(parents=True,exist_ok=True)
    gui=source('src/qt/guiutil.cpp');units=source('src/qt/bitcoinunits.cpp');header=source('src/qt/bitcoinunits.h')
    uri=gui[gui.index('bool parseBitcoinURI(const QUrl'):gui.index('QString formatBitcoinURI(')]
    decimals=units[units.index('int BitcoinUnits::decimals('):units.index('QString BitcoinUnits::format(')]
    parse=units[units.index('bool BitcoinUnits::parse('):units.index('QString BitcoinUnits::getAmountColumnTitle(')]
    spaces=header[header.index('    static QString removeSpaces('):header.index('    //! Return maximum number')]
    text='''#include <QtCore>
#include <iostream>
#include <cassert>
using CAmount=qint64;
constexpr int THIN_SP_CP=0x2009;
enum class BitcoinUnit {BTC,mBTC,uBTC,SAT};
struct SendCoinsRecipient {QString address,label,message;CAmount amount=0;};
class BitcoinUnits {public:using Unit=BitcoinUnit;
static int decimals(Unit);
static bool parse(Unit,const QString&,CAmount*);
'''+spaces+'};\n'+decimals+parse+'\nnamespace GUIUtil {\n'+uri+'''}
int main(){std::string line;while(std::getline(std::cin,line)){
 SendCoinsRecipient r;bool ok=GUIUtil::parseBitcoinURI(QString::fromUtf8(line.data(),line.size()),&r);
 QJsonObject o{{"valid",ok},{"address",r.address},{"amount",QString::number(r.amount)},{"label",r.label},{"message",r.message}};
 std::cout<<QJsonDocument(o).toJson(QJsonDocument::Compact).toStdString()<<std::endl;
}}
'''
    cpp=OUT/'core_uri_oracle.cpp';cpp.write_text(text)
    flags=shlex.split(subprocess.check_output(['pkg-config','--cflags','--libs','Qt5Core'],text=True))
    subprocess.run(['g++','-std=c++17','-fPIC',str(cpp),'-o',str(OUT/'core_uri_oracle'),*flags],check=True)
    report=dict(status='PASS',scope='Exact pinned GUIUtil parseBitcoinURI overloads + BitcoinUnits decimals/parse/removeSpaces compiled against existing Qt5Core; minimal recipient adapter; not full GUI or scanner certification',core_commit=PIN,qt_version=subprocess.check_output(['pkg-config','--modversion','Qt5Core'],text=True).strip(),source_sha256={n:hashlib.sha256((CORE/n).read_bytes()).hexdigest() for n in ['src/qt/guiutil.cpp','src/qt/bitcoinunits.cpp','src/qt/bitcoinunits.h']},adapter_sha256=hashlib.sha256(cpp.read_bytes()).hexdigest(),binary_sha256=hashlib.sha256((OUT/'core_uri_oracle').read_bytes()).hexdigest())
    (OUT/'oracle-build.json').write_text(json.dumps(report,indent=2)+'\n');print('PASS: persistent test-only pinned Core Qt URI parser adapter')


if __name__=='__main__':build()
