---
dataset_info:
  features:
  - name: french
    dtype: string
  - name: wolof
    dtype: string
  - name: sources
    dtype: string
  splits:
  - name: train
    num_bytes: 3973962
    num_examples: 17777
  download_size: 2681408
  dataset_size: 3973962
configs:
- config_name: default
  data_files:
  - split: train
    path: data/train-*
language:
- wo
- fr
---


<p align="center">
  <img src="https://huggingface.co/datasets/galsenai/french-wolof-translation/resolve/main/distribution.png" />
</p>