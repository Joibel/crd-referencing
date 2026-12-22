# Every CRD tested, largest saving first

Protobuf bytes, generated with the project's own controller-gen options.
"Baseline" says whether the generated schema is identical to the one the project commits.

| CRD | Project | Without refs | With refs | Saved | % | Baseline |
|---|---|--:|--:|--:|--:|---|
| workflows.argoproj.io | argo-workflows | 4,244,936 | 272,545 | 3,972,391 | 94% | differs (committed: 1,264,209) |
| cronworkflows.argoproj.io | argo-workflows | 1,679,256 | 253,950 | 1,425,306 | 85% | differs (committed: 1,202,445) |
| clusterworkflowtemplates.argoproj.io | argo-workflows | 1,673,834 | 248,852 | 1,424,982 | 85% | differs (committed: 1,198,791) |
| workflowtemplates.argoproj.io | argo-workflows | 1,673,765 | 248,783 | 1,424,982 | 85% | differs (committed: 1,198,722) |
| applicationsets.argoproj.io | argo-cd | 1,251,811 | 62,462 | 1,189,349 | 95% | differs (committed: 569,588) |
| llminferenceservices.serving.kserve.io | kserve | 1,029,544 | 155,912 | 873,632 | 85% | differs (committed: 1,029,802) |
| llminferenceserviceconfigs.serving.kserve.io | kserve | 1,021,298 | 149,548 | 871,750 | 85% | differs (committed: 961,081) |
| agents.agent.k8s.elastic.co | cloud-on-k8s | 984,376 | 217,777 | 766,599 | 78% | identical |
| inferenceservices.serving.kserve.io | kserve | 820,762 | 101,431 | 719,331 | 88% | differs (committed: 777,888) |
| kibanas.kibana.k8s.elastic.co | cloud-on-k8s | 990,149 | 390,361 | 599,788 | 61% | identical |
| alertmanagerconfigs.monitoring.coreos.com | prometheus-operator | 703,008 | 146,017 | 556,991 | 79% | identical |
| workflowtasksets.argoproj.io | argo-workflows | 732,053 | 219,380 | 512,673 | 70% | differs (committed: 252,660) |
| beats.beat.k8s.elastic.co | cloud-on-k8s | 638,364 | 185,108 | 453,256 | 71% | identical |
| autoscalingrunnersets.actions.github.com | actions-runner-controller | 623,265 | 172,399 | 450,866 | 72% | differs (committed: 623,176) |
| rayjobs.ray.io | kuberay | 522,363 | 110,208 | 412,155 | 79% | differs (committed: 522,189) |
| elasticsearches.elasticsearch.k8s.elastic.co | cloud-on-k8s | 769,679 | 426,986 | 342,693 | 45% | identical |
| apmservers.apm.k8s.elastic.co | cloud-on-k8s | 670,312 | 383,729 | 286,583 | 43% | identical |
| enterprisesearches.enterprisesearch.k8s.elastic.co | cloud-on-k8s | 669,342 | 382,759 | 286,583 | 43% | identical |
| scheduledsparkapplications.sparkoperator.k8s.io | spark-operator | 443,344 | 161,365 | 281,979 | 64% | identical |
| sparkapplications.sparkoperator.k8s.io | spark-operator | 443,340 | 161,361 | 281,979 | 64% | identical |
| rayservices.ray.io | kuberay | 380,188 | 109,741 | 270,447 | 71% | differs (committed: 380,060) |
| scrapeconfigs.monitoring.coreos.com | prometheus-operator | 371,795 | 101,454 | 270,341 | 73% | identical |
| rayclusters.ray.io | kuberay | 361,922 | 105,199 | 256,723 | 71% | differs (committed: 361,794) |
| vmclusters.operator.victoriametrics.com | victoriametrics-operator | 308,005 | 69,179 | 238,826 | 78% | differs (committed: 219,286) |
| vlclusters.operator.victoriametrics.com | victoriametrics-operator | 293,572 | 66,240 | 227,332 | 77% | differs (committed: 181,350) |
| vtclusters.operator.victoriametrics.com | victoriametrics-operator | 292,200 | 65,045 | 227,155 | 78% | differs (committed: 176,263) |
| runnerdeployments.actions.summerwind.dev | actions-runner-controller | 365,985 | 150,574 | 215,411 | 59% | differs (committed: 365,870) |
| runnerreplicasets.actions.summerwind.dev | actions-runner-controller | 365,025 | 149,614 | 215,411 | 59% | differs (committed: 364,910) |
| runners.actions.summerwind.dev | actions-runner-controller | 365,080 | 151,291 | 213,789 | 59% | differs (committed: 364,965) |
| prometheuses.monitoring.coreos.com | prometheus-operator | 491,124 | 277,349 | 213,775 | 44% | identical |
| raycronjobs.ray.io | kuberay | 271,471 | 58,761 | 212,710 | 78% | differs (committed: 271,366) |
| vmdistributed.operator.victoriametrics.com | victoriametrics-operator | 239,411 | 66,347 | 173,064 | 72% | differs (committed: 316,327) |
| prometheusagents.monitoring.coreos.com | prometheus-operator | 418,728 | 247,717 | 171,011 | 41% | identical |
| applications.argoproj.io | argo-cd | 214,207 | 43,853 | 170,354 | 80% | identical |
| cephclusters.ceph.rook.io | rook | 261,613 | 92,931 | 168,682 | 64% | differs (committed: 164,598) |
| vldistributed.operator.victoriametrics.com | victoriametrics-operator | 229,351 | 65,564 | 163,787 | 71% | differs (committed: 284,710) |
| alertmanagers.monitoring.coreos.com | prometheus-operator | 358,848 | 196,138 | 162,710 | 45% | identical |
| jobsets.jobset.x-k8s.io | jobset | 380,080 | 225,731 | 154,349 | 41% | differs (committed: 379,954) |
| logstashes.logstash.k8s.elastic.co | cloud-on-k8s | 365,377 | 211,821 | 153,556 | 42% | identical |
| runnersets.actions.summerwind.dev | actions-runner-controller | 340,134 | 186,969 | 153,165 | 45% | differs (committed: 340,045) |
| rollouts.argoproj.io | argo-rollouts | 354,533 | 206,174 | 148,359 | 42% | differs (committed: 283,334) |
| thanosrulers.monitoring.coreos.com | prometheus-operator | 351,788 | 204,842 | 146,946 | 42% | identical |
| autoopsagentpolicies.autoops.k8s.elastic.co | cloud-on-k8s | 320,502 | 174,498 | 146,004 | 46% | identical |
| deploymentruntimeconfigs.pkg.crossplane.io | crossplane-pkg | 317,326 | 172,316 | 145,010 | 46% | differs (committed: 317,273) |
| poolers.postgresql.cnpg.io | cloudnative-pg | 342,591 | 198,037 | 144,554 | 42% | differs (committed: 342,531) |
| workloads.kueue.x-k8s.io | kueue | 346,782 | 202,597 | 144,185 | 42% | identical |
| elasticmapsservers.maps.k8s.elastic.co | cloud-on-k8s | 337,446 | 193,596 | 143,850 | 43% | identical |
| packageregistries.packageregistry.k8s.elastic.co | cloud-on-k8s | 334,402 | 190,552 | 143,850 | 43% | identical |
| autoscalinglisteners.actions.github.com | actions-runner-controller | 315,219 | 171,656 | 143,563 | 46% | identical |
| ephemeralrunners.actions.github.com | actions-runner-controller | 313,384 | 170,455 | 142,929 | 46% | differs (committed: 313,308) |
| ephemeralrunnersets.actions.github.com | actions-runner-controller | 313,460 | 170,531 | 142,929 | 46% | differs (committed: 313,384) |
| analysisruns.argoproj.io | argo-rollouts | 332,158 | 193,819 | 138,339 | 42% | differs (committed: 261,150) |
| analysistemplates.argoproj.io | argo-rollouts | 326,351 | 188,351 | 138,000 | 42% | differs (committed: 255,342) |
| clusteranalysistemplates.argoproj.io | argo-rollouts | 326,391 | 188,391 | 138,000 | 42% | differs (committed: 255,382) |
| scaledjobs.keda.sh | keda | 315,379 | 178,351 | 137,028 | 43% | identical |
| experiments.argoproj.io | argo-rollouts | 303,670 | 166,747 | 136,923 | 45% | differs (committed: 232,471) |
| tasks.tekton.dev | tekton-pipeline | 259,940 | 123,040 | 136,900 | 53% | differs (committed: 235,784) |
| cephnfses.ceph.rook.io | rook | 174,119 | 65,196 | 108,923 | 63% | differs (committed: 52,890) |
| httproutes.gateway.networking.k8s.io | gateway-api | 299,557 | 190,777 | 108,780 | 36% | differs (committed: 285,770) |
| opentelemetrycollectors.opentelemetry.io | opentelemetry-operator | 207,542 | 103,749 | 103,793 | 50% | identical |
| kubevirts.kubevirt.io | kubevirt | 160,173 | 60,933 | 99,240 | 62% | not checked |
| clustersecretstores.external-secrets.io | external-secrets | 223,738 | 128,829 | 94,909 | 42% | identical |
| secretstores.external-secrets.io | external-secrets | 223,697 | 128,788 | 94,909 | 42% | identical |
| vmscrapeconfigs.operator.victoriametrics.com | victoriametrics-operator | 126,639 | 32,076 | 94,563 | 75% | differs (committed: 347,783) |
| vmestimators.operator.victoriametrics.com | victoriametrics-operator | 137,613 | 50,320 | 87,293 | 63% | differs (committed: 106,235) |
| clusters.postgresql.cnpg.io | cloudnative-pg | 280,722 | 199,135 | 81,587 | 29% | identical |
| taskruns.tekton.dev | tekton-pipeline | 260,350 | 179,212 | 81,138 | 31% | differs (committed: 250,459) |
| clusterissuers.cert-manager.io | cert-manager | 143,790 | 74,623 | 69,167 | 48% | identical |
| issuers.cert-manager.io | cert-manager | 143,670 | 74,503 | 69,167 | 48% | identical |
| pipelineruns.tekton.dev | tekton-pipeline | 207,296 | 138,450 | 68,846 | 33% | differs (committed: 192,114) |
| challenges.acme.cert-manager.io | cert-manager | 120,809 | 54,652 | 66,157 | 55% | identical |
| clusterclasses.cluster.x-k8s.io | cluster-api | 201,795 | 140,839 | 60,956 | 30% | identical |
| vmagents.operator.victoriametrics.com | victoriametrics-operator | 122,249 | 62,664 | 59,585 | 49% | differs (committed: 241,127) |
| vmalertmanagerconfigs.operator.victoriametrics.com | victoriametrics-operator | 85,820 | 26,318 | 59,502 | 69% | differs (committed: 141,490) |
| clusterservingruntimes.serving.kserve.io | kserve | 83,276 | 33,026 | 50,250 | 60% | identical |
| servingruntimes.serving.kserve.io | kserve | 83,244 | 32,994 | 50,250 | 60% | identical |
| virtualmachines.kubevirt.io | kubevirt | 183,058 | 134,032 | 49,026 | 27% | not checked |
| vmsingles.operator.victoriametrics.com | victoriametrics-operator | 101,621 | 54,238 | 47,383 | 47% | differs (committed: 171,086) |
| instrumentations.opentelemetry.io | opentelemetry-operator | 57,586 | 14,204 | 43,382 | 75% | identical |
| vmalerts.operator.victoriametrics.com | victoriametrics-operator | 88,670 | 46,654 | 42,016 | 47% | differs (committed: 85,727) |
| cephobjectstores.ceph.rook.io | rook | 126,021 | 85,922 | 40,099 | 32% | differs (committed: 70,493) |
| virtualmachinepools.pool.kubevirt.io | kubevirt | 171,708 | 132,773 | 38,935 | 23% | not checked |
| vmalertmanagers.operator.victoriametrics.com | victoriametrics-operator | 91,378 | 52,549 | 38,829 | 42% | differs (committed: 141,833) |
| vmanomalies.operator.victoriametrics.com | victoriametrics-operator | 87,166 | 48,471 | 38,695 | 44% | differs (committed: 129,744) |
| kubeadmconfigs.bootstrap.cluster.x-k8s.io | cluster-api | 145,810 | 107,306 | 38,504 | 26% | identical |
| kubeadmconfigtemplates.bootstrap.cluster.x-k8s.io | cluster-api | 136,837 | 98,333 | 38,504 | 28% | identical |
| kubeadmcontrolplanes.controlplane.cluster.x-k8s.io | cluster-api | 185,337 | 146,833 | 38,504 | 21% | identical |
| kubeadmcontrolplanetemplates.controlplane.cluster.x-k8s.io | cluster-api | 157,593 | 119,089 | 38,504 | 24% | identical |
| targetallocators.opentelemetry.io | opentelemetry-operator | 81,883 | 43,504 | 38,379 | 47% | identical |
| virtualmachineinstances.kubevirt.io | kubevirt | 169,777 | 131,670 | 38,107 | 22% | not checked |
| vtagents.operator.victoriametrics.com | victoriametrics-operator | 89,766 | 52,700 | 37,066 | 41% | differs (committed: 134,854) |
| vmauths.operator.victoriametrics.com | victoriametrics-operator | 89,099 | 53,719 | 35,380 | 40% | differs (committed: 126,782) |
| workflowartifactgctasks.argoproj.io | argo-workflows | 60,539 | 26,328 | 34,211 | 57% | differs (committed: 23,463) |
| cephfilesystems.ceph.rook.io | rook | 82,896 | 48,833 | 34,063 | 41% | differs (committed: 49,497) |
| virtualmachinesnapshotcontents.snapshot.kubevirt.io | kubevirt | 193,545 | 159,874 | 33,671 | 17% | not checked |
| vlagents.operator.victoriametrics.com | victoriametrics-operator | 80,908 | 47,471 | 33,437 | 41% | differs (committed: 111,471) |
| eventsources.argoproj.io | argo-events | 95,542 | 62,504 | 33,038 | 35% | differs (committed: 485) |
| virtualmachineinstancereplicasets.kubevirt.io | kubevirt | 134,388 | 102,808 | 31,580 | 23% | not checked |
| vlogs.operator.victoriametrics.com | victoriametrics-operator | 70,750 | 41,914 | 28,836 | 41% | differs (committed: 3,650) |
| sensors.argoproj.io | argo-events | 76,573 | 47,830 | 28,743 | 38% | differs (committed: 460) |
| vlsingles.operator.victoriametrics.com | victoriametrics-operator | 68,691 | 40,511 | 28,180 | 41% | differs (committed: 67,401) |
| vtsingles.operator.victoriametrics.com | victoriametrics-operator | 67,333 | 39,275 | 28,058 | 42% | differs (committed: 62,327) |
| eventbuses.argoproj.io | argo-events | 44,945 | 17,148 | 27,797 | 62% | not committed |
| clusters.cluster.x-k8s.io | cluster-api | 142,319 | 115,831 | 26,488 | 19% | identical |
| clustergenerators.generators.external-secrets.io | external-secrets | 78,008 | 54,482 | 23,526 | 30% | identical |
| grpcroutes.gateway.networking.k8s.io | gateway-api | 80,588 | 57,101 | 23,487 | 29% | differs (committed: 74,603) |
| cephcosidrivers.ceph.rook.io | rook | 45,269 | 24,169 | 21,100 | 47% | differs (committed: 13,449) |
| cephfilesystemmirrors.ceph.rook.io | rook | 47,705 | 26,605 | 21,100 | 44% | differs (committed: 15,860) |
| cephnvmeofgateways.ceph.rook.io | rook | 55,935 | 34,837 | 21,098 | 38% | differs (committed: 23,370) |
| cephrbdmirrors.ceph.rook.io | rook | 48,038 | 26,940 | 21,098 | 44% | differs (committed: 16,195) |
| pipelines.tekton.dev | tekton-pipeline | 49,702 | 30,293 | 19,409 | 39% | differs (committed: 33,730) |
| gateways.gateway.networking.k8s.io | gateway-api | 147,507 | 130,163 | 17,344 | 12% | differs (committed: 143,466) |
| probes.monitoring.coreos.com | prometheus-operator | 41,310 | 26,627 | 14,683 | 36% | identical |
| tlsroutes.gateway.networking.k8s.io | gateway-api | 106,979 | 92,904 | 14,075 | 13% | differs (committed: 89,169) |
| podmonitors.monitoring.coreos.com | prometheus-operator | 41,470 | 28,917 | 12,553 | 30% | identical |
| workfloweventbindings.argoproj.io | argo-workflows | 36,607 | 24,708 | 11,899 | 33% | differs (committed: 36,575) |
| workflowtaskresults.argoproj.io | argo-workflows | 35,984 | 24,085 | 11,899 | 33% | identical |
| servicemonitors.monitoring.coreos.com | prometheus-operator | 42,702 | 31,082 | 11,620 | 27% | identical |
| tcproutes.gateway.networking.k8s.io | gateway-api | 62,517 | 53,131 | 9,386 | 15% | differs (committed: 53,227) |
| udproutes.gateway.networking.k8s.io | gateway-api | 62,487 | 53,101 | 9,386 | 15% | differs (committed: 53,197) |
| vaultdynamicsecrets.generators.external-secrets.io | external-secrets | 30,127 | 21,040 | 9,087 | 30% | identical |
| opampbridges.opentelemetry.io | opentelemetry-operator | 37,370 | 29,836 | 7,534 | 20% | identical |
| cephobjectzones.ceph.rook.io | rook | 22,080 | 14,986 | 7,094 | 32% | identical |
| machinedrainrules.cluster.x-k8s.io | cluster-api | 24,144 | 17,428 | 6,716 | 28% | identical |
| vmprobes.operator.victoriametrics.com | victoriametrics-operator | 16,168 | 10,480 | 5,688 | 35% | differs (committed: 44,133) |
| clusterqueues.kueue.x-k8s.io | kueue | 33,467 | 27,894 | 5,573 | 17% | identical |
| inferencegraphs.serving.kserve.io | kserve | 12,630 | 8,052 | 4,578 | 36% | identical |
| cohorts.kueue.x-k8s.io | kueue | 17,430 | 13,012 | 4,418 | 25% | identical |
| clusterpushsecrets.external-secrets.io | external-secrets | 19,814 | 15,589 | 4,225 | 21% | identical |
| preemptionconfigs.kueue.x-k8s.io | kueue | 21,449 | 17,257 | 4,192 | 20% | identical |
| clusterstoragecontainers.serving.kserve.io | kserve | 15,036 | 10,923 | 4,113 | 27% | identical |
| clustertriggerauthentications.keda.sh | keda | 16,245 | 12,201 | 4,044 | 25% | identical |
| triggerauthentications.keda.sh | keda | 16,146 | 12,102 | 4,044 | 25% | identical |
| machinepools.cluster.x-k8s.io | cluster-api | 50,208 | 46,613 | 3,595 | 7% | identical |
| runs.tekton.dev | tekton-pipeline | 52,793 | 49,254 | 3,539 | 7% | not committed |
| machines.cluster.x-k8s.io | cluster-api | 53,451 | 49,951 | 3,500 | 7% | identical |
| pushsecrets.external-secrets.io | external-secrets | 17,976 | 14,613 | 3,363 | 19% | identical |
| clusterexternalsecrets.external-secrets.io | external-secrets | 25,048 | 21,951 | 3,097 | 12% | identical |
| vmnodescrapes.operator.victoriametrics.com | victoriametrics-operator | 11,736 | 8,771 | 2,965 | 25% | differs (committed: 31,891) |
| vmpodscrapes.operator.victoriametrics.com | victoriametrics-operator | 12,756 | 9,791 | 2,965 | 23% | differs (committed: 34,513) |
| vmservicescrapes.operator.victoriametrics.com | victoriametrics-operator | 12,851 | 9,886 | 2,965 | 23% | differs (committed: 34,790) |
| vmstaticscrapes.operator.victoriametrics.com | victoriametrics-operator | 11,545 | 8,580 | 2,965 | 26% | differs (committed: 31,029) |
| databases.postgresql.cnpg.io | cloudnative-pg | 21,533 | 18,736 | 2,797 | 13% | identical |
| schedules.velero.io | velero | 17,930 | 15,235 | 2,695 | 15% | identical |
| backups.velero.io | velero | 21,036 | 18,345 | 2,691 | 13% | identical |
| restores.velero.io | velero | 19,092 | 16,636 | 2,456 | 13% | identical |
| datavolumetemplatespecs.kubevirt.io | kubevirt | 23,712 | 21,328 | 2,384 | 10% | not checked |
| customruns.tekton.dev | tekton-pipeline | 32,483 | 30,255 | 2,228 | 7% | differs (committed: 27,839) |
| elasticsearchautoscalers.autoscaling.k8s.elastic.co | cloud-on-k8s | 10,274 | 8,104 | 2,170 | 21% | identical |
| preemptionlimits.kueue.x-k8s.io | kueue | 7,905 | 5,786 | 2,119 | 27% | identical |
| virtualmachineinstancepresets.kubevirt.io | kubevirt | 43,424 | 41,383 | 2,041 | 5% | not checked |
| virtualmachineexports.export.kubevirt.io | kubevirt | 8,729 | 6,702 | 2,027 | 23% | not checked |
| compositeresourcedefinitions.apiextensions.crossplane.io | crossplane-apiextensions | 46,906 | 44,896 | 2,010 | 4% | identical |
| externalsecrets.external-secrets.io | external-secrets | 21,039 | 19,030 | 2,009 | 10% | identical |
| machinesets.cluster.x-k8s.io | cluster-api | 54,212 | 52,300 | 1,912 | 4% | identical |
| machinedeployments.cluster.x-k8s.io | cluster-api | 61,025 | 59,115 | 1,910 | 3% | identical |
| sparkconnects.sparkoperator.k8s.io | spark-operator | 35,172 | 33,376 | 1,796 | 5% | identical |
| stackconfigpolicies.stackconfigpolicy.k8s.elastic.co | cloud-on-k8s | 13,531 | 11,757 | 1,774 | 13% | identical |
| listenersets.gateway.networking.k8s.io | gateway-api | 37,428 | 35,706 | 1,722 | 5% | differs (committed: 37,658) |
| virtualmachineclusterpreferences.instancetype.kubevirt.io | kubevirt | 23,849 | 22,191 | 1,658 | 7% | not checked |
| virtualmachinepreferences.instancetype.kubevirt.io | kubevirt | 23,806 | 22,148 | 1,658 | 7% | not checked |
| scaledobjects.keda.sh | keda | 13,280 | 11,676 | 1,604 | 12% | identical |
| localmodelnodegroups.serving.kserve.io | kserve | 14,733 | 13,455 | 1,278 | 9% | identical |
| cephblockpools.ceph.rook.io | rook | 17,652 | 16,511 | 1,141 | 6% | identical |
| cephblockpoolradosnamespaces.ceph.rook.io | rook | 9,966 | 8,829 | 1,137 | 11% | identical |
| usages.apiextensions.crossplane.io | crossplane-apiextensions | 11,440 | 10,313 | 1,127 | 10% | identical |
| githubaccesstokens.generators.external-secrets.io | external-secrets | 4,991 | 4,189 | 802 | 16% | identical |
| vmusers.operator.victoriametrics.com | victoriametrics-operator | 9,887 | 9,157 | 730 | 7% | differs (committed: 26,318) |
| ecrauthorizationtokens.generators.external-secrets.io | external-secrets | 5,721 | 5,044 | 677 | 12% | identical |
| stssessiontokens.generators.external-secrets.io | external-secrets | 6,082 | 5,405 | 677 | 11% | identical |
| cloudeventsources.eventing.keda.sh | keda | 4,894 | 4,304 | 590 | 12% | identical |
| clustercloudeventsources.eventing.keda.sh | keda | 4,858 | 4,268 | 590 | 12% | identical |
| functions.pkg.crossplane.io | crossplane-pkg | 18,145 | 17,577 | 568 | 3% | identical |
| localqueues.kueue.x-k8s.io | kueue | 9,403 | 8,835 | 568 | 6% | identical |
| virtualmachineinstancemigrations.kubevirt.io | kubevirt | 20,470 | 19,960 | 510 | 2% | not checked |
| backups.postgresql.cnpg.io | cloudnative-pg | 13,099 | 12,629 | 470 | 4% | identical |
| certificates.cert-manager.io | cert-manager | 31,160 | 30,733 | 427 | 1% | identical |
| webhooks.generators.external-secrets.io | external-secrets | 5,689 | 5,265 | 424 | 7% | identical |
| gcraccesstokens.generators.external-secrets.io | external-secrets | 8,375 | 7,960 | 415 | 5% | identical |
| cephbuckettopics.ceph.rook.io | rook | 6,384 | 6,029 | 355 | 6% | identical |
| cephobjectstoreusers.ceph.rook.io | rook | 15,153 | 14,800 | 353 | 2% | identical |
| backupstoragelocations.velero.io | velero | 6,116 | 5,763 | 353 | 6% | identical |
| appprojects.argoproj.io | argo-cd | 12,220 | 11,987 | 233 | 2% | identical |
| acraccesstokens.generators.external-secrets.io | external-secrets | 6,286 | 6,112 | 174 | 3% | identical |
| virtualmachineclones.clone.kubevirt.io | kubevirt | 5,845 | 5,716 | 129 | 2% | not checked |
| horizontalrunnerautoscalers.actions.summerwind.dev | actions-runner-controller | 9,867 | 9,867 | 0 | 0% | identical |
| orders.acme.cert-manager.io | cert-manager | 8,249 | 8,249 | 0 | 0% | identical |
| certificaterequests.cert-manager.io | cert-manager | 9,018 | 9,018 | 0 | 0% | identical |
| clusterimagecatalogs.postgresql.cnpg.io | cloudnative-pg | 6,448 | 6,448 | 0 | 0% | identical |
| databaseroles.postgresql.cnpg.io | cloudnative-pg | 20,826 | 20,826 | 0 | 0% | identical |
| failoverquorums.postgresql.cnpg.io | cloudnative-pg | 1,981 | 1,981 | 0 | 0% | identical |
| imagecatalogs.postgresql.cnpg.io | cloudnative-pg | 6,395 | 6,395 | 0 | 0% | identical |
| publications.postgresql.cnpg.io | cloudnative-pg | 5,025 | 5,025 | 0 | 0% | identical |
| scheduledbackups.postgresql.cnpg.io | cloudnative-pg | 6,067 | 6,067 | 0 | 0% | identical |
| subscriptions.postgresql.cnpg.io | cloudnative-pg | 3,932 | 3,932 | 0 | 0% | identical |
| clusterresourcesetbindings.addons.cluster.x-k8s.io | cluster-api | 6,088 | 6,088 | 0 | 0% | identical |
| clusterresourcesets.addons.cluster.x-k8s.io | cluster-api | 16,307 | 16,307 | 0 | 0% | identical |
| machinehealthchecks.cluster.x-k8s.io | cluster-api | 33,282 | 33,282 | 0 | 0% | identical |
| ipaddressclaims.ipam.cluster.x-k8s.io | cluster-api | 17,760 | 17,760 | 0 | 0% | identical |
| ipaddresses.ipam.cluster.x-k8s.io | cluster-api | 8,298 | 8,298 | 0 | 0% | identical |
| extensionconfigs.runtime.cluster.x-k8s.io | cluster-api | 21,003 | 21,003 | 0 | 0% | identical |
| compositionrevisions.apiextensions.crossplane.io | crossplane-apiextensions | 11,370 | 11,370 | 0 | 0% | identical |
| compositions.apiextensions.crossplane.io | crossplane-apiextensions | 10,223 | 10,223 | 0 | 0% | identical |
| environmentconfigs.apiextensions.crossplane.io | crossplane-apiextensions | 1,595 | 1,595 | 0 | 0% | identical |
| managedresourceactivationpolicies.apiextensions.crossplane.io | crossplane-apiextensions | 3,374 | 3,374 | 0 | 0% | identical |
| managedresourcedefinitions.apiextensions.crossplane.io | crossplane-apiextensions | 17,496 | 17,496 | 0 | 0% | identical |
| configurationrevisions.pkg.crossplane.io | crossplane-pkg | 7,713 | 7,713 | 0 | 0% | identical |
| configurations.pkg.crossplane.io | crossplane-pkg | 7,943 | 7,943 | 0 | 0% | identical |
| functionrevisions.pkg.crossplane.io | crossplane-pkg | 17,910 | 17,910 | 0 | 0% | identical |
| imageconfigs.pkg.crossplane.io | crossplane-pkg | 6,957 | 6,957 | 0 | 0% | identical |
| locks.pkg.crossplane.io | crossplane-pkg | 4,311 | 4,311 | 0 | 0% | identical |
| providerrevisions.pkg.crossplane.io | crossplane-pkg | 8,965 | 8,965 | 0 | 0% | identical |
| providers.pkg.crossplane.io | crossplane-pkg | 8,322 | 8,322 | 0 | 0% | identical |
| beyondtrustworkloadcredentialsdynamicsecrets.generators.external-secrets.io | external-secrets | 7,479 | 7,479 | 0 | 0% | identical |
| cloudsmithaccesstokens.generators.external-secrets.io | external-secrets | 2,687 | 2,687 | 0 | 0% | identical |
| fakes.generators.external-secrets.io | external-secrets | 1,703 | 1,703 | 0 | 0% | identical |
| generatorstates.generators.external-secrets.io | external-secrets | 3,069 | 3,069 | 0 | 0% | identical |
| gitlabdeploytokens.generators.external-secrets.io | external-secrets | 4,240 | 4,240 | 0 | 0% | identical |
| grafanas.generators.external-secrets.io | external-secrets | 4,007 | 4,007 | 0 | 0% | identical |
| mfas.generators.external-secrets.io | external-secrets | 2,537 | 2,537 | 0 | 0% | identical |
| passwords.generators.external-secrets.io | external-secrets | 3,225 | 3,225 | 0 | 0% | identical |
| quayaccesstokens.generators.external-secrets.io | external-secrets | 2,454 | 2,454 | 0 | 0% | identical |
| sshkeys.generators.external-secrets.io | external-secrets | 1,780 | 1,780 | 0 | 0% | identical |
| uuids.generators.external-secrets.io | external-secrets | 1,299 | 1,299 | 0 | 0% | identical |
| backendtlspolicies.gateway.networking.k8s.io | gateway-api | 56,634 | 56,634 | 0 | 0% | differs (committed: 52,299) |
| gatewayclasses.gateway.networking.k8s.io | gateway-api | 17,883 | 17,883 | 0 | 0% | differs (committed: 15,005) |
| referencegrants.gateway.networking.k8s.io | gateway-api | 8,953 | 8,953 | 0 | 0% | identical |
| withtriggers.keda.sh | keda | 2,401 | 2,401 | 0 | 0% | not committed |
| localmodelcaches.serving.kserve.io | kserve | 2,147 | 2,147 | 0 | 0% | differs (committed: 2,869) |
| localmodelnamespacecaches.serving.kserve.io | kserve | 2,195 | 2,195 | 0 | 0% | differs (committed: 3,333) |
| localmodelnodes.serving.kserve.io | kserve | 1,386 | 1,386 | 0 | 0% | identical |
| trainedmodels.serving.kserve.io | kserve | 2,109 | 2,109 | 0 | 0% | identical |
| virtualmachineclusterinstancetypes.instancetype.kubevirt.io | kubevirt | 10,014 | 10,014 | 0 | 0% | not checked |
| virtualmachineinstancetypes.instancetype.kubevirt.io | kubevirt | 10,040 | 10,040 | 0 | 0% | not checked |
| migrationpolicies.migrations.kubevirt.io | kubevirt | 6,610 | 6,610 | 0 | 0% | not checked |
| virtualmachinerestores.snapshot.kubevirt.io | kubevirt | 4,869 | 4,869 | 0 | 0% | not checked |
| virtualmachinesnapshots.snapshot.kubevirt.io | kubevirt | 6,016 | 6,016 | 0 | 0% | not checked |
| admissionchecks.kueue.x-k8s.io | kueue | 4,175 | 4,175 | 0 | 0% | identical |
| capacitybufferconfigs.kueue.x-k8s.io | kueue | 3,394 | 3,394 | 0 | 0% | identical |
| capacityproviders.kueue.x-k8s.io | kueue | 6,182 | 6,182 | 0 | 0% | identical |
| dynamicquotaorchestrators.kueue.x-k8s.io | kueue | 7,553 | 7,553 | 0 | 0% | identical |
| multikueuecapacityproviderconfigs.kueue.x-k8s.io | kueue | 2,378 | 2,378 | 0 | 0% | identical |
| multikueueclusters.kueue.x-k8s.io | kueue | 4,536 | 4,536 | 0 | 0% | identical |
| multikueueconfigs.kueue.x-k8s.io | kueue | 2,065 | 2,065 | 0 | 0% | identical |
| provisioningrequestconfigs.kueue.x-k8s.io | kueue | 5,292 | 5,292 | 0 | 0% | identical |
| resourceflavors.kueue.x-k8s.io | kueue | 6,470 | 6,470 | 0 | 0% | identical |
| topologies.kueue.x-k8s.io | kueue | 2,279 | 2,279 | 0 | 0% | identical |
| workloadpriorityclasses.kueue.x-k8s.io | kueue | 1,936 | 1,936 | 0 | 0% | identical |
| clusterobservabilities.opentelemetry.io | opentelemetry-operator | 3,501 | 3,501 | 0 | 0% | identical |
| prometheusrules.monitoring.coreos.com | prometheus-operator | 7,873 | 7,873 | 0 | 0% | identical |
| cephbucketnotifications.ceph.rook.io | rook | 4,016 | 4,016 | 0 | 0% | identical |
| cephclients.ceph.rook.io | rook | 5,156 | 5,156 | 0 | 0% | identical |
| cephfilesystemsubvolumegroups.ceph.rook.io | rook | 4,677 | 4,677 | 0 | 0% | identical |
| cephobjectrealms.ceph.rook.io | rook | 2,514 | 2,514 | 0 | 0% | identical |
| cephobjectstoreaccounts.ceph.rook.io | rook | 3,143 | 3,143 | 0 | 0% | identical |
| cephobjectzonegroups.ceph.rook.io | rook | 2,345 | 2,345 | 0 | 0% | identical |
| stepactions.tekton.dev | tekton-pipeline | 41,690 | 41,690 | 0 | 0% | differs (committed: 39,252) |
| verificationpolicies.tekton.dev | tekton-pipeline | 4,096 | 4,096 | 0 | 0% | identical |
| backuprepositories.velero.io | velero | 3,333 | 3,333 | 0 | 0% | identical |
| deletebackuprequests.velero.io | velero | 1,911 | 1,911 | 0 | 0% | identical |
| downloadrequests.velero.io | velero | 3,320 | 3,320 | 0 | 0% | identical |
| podvolumebackups.velero.io | velero | 8,064 | 8,064 | 0 | 0% | identical |
| podvolumerestores.velero.io | velero | 7,333 | 7,333 | 0 | 0% | identical |
| serverstatusrequests.velero.io | velero | 2,447 | 2,447 | 0 | 0% | identical |
| volumesnapshotlocations.velero.io | velero | 2,808 | 2,808 | 0 | 0% | identical |
| vmanomalyconfigs.operator.victoriametrics.com | victoriametrics-operator | 1,404 | 1,404 | 0 | 0% | differs (committed: 3,687) |
| vmrules.operator.victoriametrics.com | victoriametrics-operator | 3,150 | 3,150 | 0 | 0% | differs (committed: 7,837) |
