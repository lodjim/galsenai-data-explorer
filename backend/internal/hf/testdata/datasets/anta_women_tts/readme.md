---
dataset_info:
  features:
  - name: audio
    dtype:
      audio:
        sampling_rate: 44100
  - name: text
    dtype: string
  splits:
  - name: train
    num_bytes: 5938096417.625
    num_examples: 19947
  download_size: 4622425790
  dataset_size: 5938096417.625
configs:
- config_name: default
  data_files:
  - split: train
    path: data/train-*
license: cc-by-4.0
task_categories:
- text-to-speech
language:
- wo
pretty_name: anta_women_tts
size_categories:
- 10K<n<100K
---
# Anta Women TTS
## Dataset Description
This is a cleaned version of the [Wolof TTS dataset](https://huggingface.co/datasets/galsenai/wolof_tts) by [GalsenAI](https://galsen.ai/). 
We extracted the `female` voice, denoised it and enhanced it with the [Resemble Enhance](https://github.com/resemble-ai/resemble-enhance) library. 
We also cleaned up the annotations by __removing special characters, emojis, Arabic and Russian characters__. 
We've corrected a few annotation errors, __but there are potentially many more to come__. 
Some lines and audios judged not qualitative enough have been removed from the dataset, reducing its size to `19947 annotated audios`.

### Speaking time

The overall speaking time is: `18h41mn46s`
> speaking time before cleaning: `18h 47mn 19s`.

The text dataset comes from _news websites_, _Wikipedia_ and _self curated text_.

## Citation
You can access the project paper at https://arxiv.org/abs/2104.02516.  
If you work on the dataset, please cite the authors below:
```
@dataset{galsenai_anta,
  author       = {GalsenAI-Lab},
  abstract     = {Anta is a cleaned version of the Baamtu Wolof TTS dataset. We extracted the female voice, denoised it and enhanced it with the Resemble Enhance library. We also cleaned up the annotations by removing special characters, emojis, Arabic and Russian characters. We've corrected a few annotation errors, but there are potentially many more to come. Some lines and audios judged not qualitative enough have been removed from the dataset, reducing its size to 19947 annotated audios.},
  title        = {Anta: Wolof female-voice Text-to-Speech dataset},
  howpublished = {\url{https://huggingface.co/datasets/galsenai/anta_women_tts}},
  year         = {2024}
}
```


## Acknowledgment
This work was carried out by [Derguene](https://huggingface.co/derguene/) and was made possible thanks to computing infrastructure support from [Caytu Robotics](https://caytu.com/).
Many thanks to them and especially to [Abdoulaye Faye](https://www.linkedin.com/in/abdfaye/) for this support.

