#!/usr/bin/env python3
"""Writes CRDS.md, the per-CRD table, from results.csv and baseline-check.csv."""
import csv
R=[r for r in csv.DictReader(open('results.csv')) if r['variant']=='as-shipped-options']
for r in R:
    r['protobuf'],r['protobuf_refs']=int(r['protobuf']),int(r['protobuf_refs'])
    r['s']=r['protobuf']-r['protobuf_refs']; r['p']=r['s']/r['protobuf']
    g,k=r['crd'].split('_',1); r['name']=k+'.'+g
R.sort(key=lambda r:-r['s'])
B={(b['project'],b['crd']):b for b in csv.DictReader(open('baseline-check.csv'))}
with open('CRDS.md','w') as o:
    o.write('# Every CRD tested, largest saving first\n\nProtobuf bytes, generated with the project\'s own controller-gen options.\n"Baseline" says whether the generated schema is identical to the one the project commits.\n\n| CRD | Project | Without refs | With refs | Saved | % | Baseline |\n|---|---|--:|--:|--:|--:|---|\n')
    for r in R:
        b=B.get((r['project'],r['name']))
        st='not checked' if b is None else 'not committed' if b['committed_path']=='not found' else 'identical' if b['schema_identical']=='true' else f"differs (committed: {int(b['committed_protobuf']):,})"
        o.write(f"| {r['name']} | {r['project']} | {r['protobuf']:,} | {r['protobuf_refs']:,} | {r['s']:,} | {r['p']:.0%} | {st} |\n")
