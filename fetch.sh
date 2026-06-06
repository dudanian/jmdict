#!/bin/sh

rm -rf data

# process dictionaries xml

wget -P data/raw http://ftp.edrdg.org/pub/Nihongo/JMdict_e.gz
wget -P data/raw http://ftp.edrdg.org/pub/Nihongo/kanjidic2.xml.gz

gunzip -k data/raw/*.gz
# add missing jmdict xml extension
mv data/raw/JMdict_e data/JMdict_e.xml
mv data/raw/kanjidic2.xml data/kanjidic2.xml

# process kradzip

wget -P data/raw http://ftp.edrdg.org/pub/Nihongo/kradzip.zip
unzip -d data/raw/kradzip data/raw/kradzip.zip

# kradzip files are in EUC-JP, we want UTF-8
for f in data/raw/kradzip/*;
    do iconv -f EUC-JP -t UTF-8 "$f" > "data/$(basename $f).txt";
done
