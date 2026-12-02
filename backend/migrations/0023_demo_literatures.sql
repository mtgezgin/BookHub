-- 0023_demo_literatures.sql — demo kataloğun edebiyatları, yazar atamaları ve biyografileri
-- (Faz 19B adım 2, #144). VERİ; şema değişmez.
--
-- 0009 ve 0012'nin ilkeleriyle:
--   - Eşleşme ADLA: yazar, author_names'teki katlanmış yazımıyla bulunur (0021'in eşleme kuralı). Yazar
--     yoksa (test veritabanı, taze kurulum) o satır hiçbir şeyi etkilemez.
--   - Tekrar çalıştırılabilir. Down bölümü YOK: `make demo-seed` ve DEPLOYMENT.md'nin ilk kurulumu bu
--     dosyayı seed'den sonra psql ile yeniden çalıştırır (seed kitapları ve yazarları migration'lardan
--     SONRA ekler); psql Down'u da koşardı. Bir değer düzeltilecekse yeni bir migration gerekir.
--   - EDİTÖRÜN YAZDIĞINA DOKUNULMAZ (spec E4): biyografi yalnız BOŞSA, edebiyat yalnız ATANMAMIŞSA
--     yazılır. Yönetici bir biyografiyi düzenlediyse ya da yazarı başka edebiyata aldıysa bu dosya
--     yeniden çalışsa da onun yazdığı kalır. Yöneticinin bilerek BOŞALTTIĞI biyografi ise yeniden
--     çalıştırmada (yalnız yerel kurulum ve ilk kurulum) yeniden dolar; canlıda migration bir kez koşar.
--   - Aynı adla ya da adresle bir edebiyat zaten varsa (yönetici açmış) o satır atlanır.
--
-- İÇERİK (spec "Açık kararlar" E1–E5, kullanıcı onayı 2026-12-02):
--   - Edebiyat, yazarın yazdığı gelenektir. Bilim, tarih ve yazılım kitaplarının yazarları edebiyatsız
--     kalır ve bu dosyada yoktur.
--   - Biyografiler: Wikidata (CC0) kaydındaki kısa tanım ve doğum/ölüm yılından kurulan birer cümle
--     (2026-12-02'de okundu; kayıt kimlikleri spec'teki tabloda). Kayıtta olmayan bilgi eklenmedi.

-- +goose Up

-- 1) Edebiyatlar.
INSERT INTO literatures (name, slug, description) VALUES
    ('Türk edebiyatı', 'turk-edebiyati', 'Türkçe yazan yazarların eserleri.'),
    ('İngiliz edebiyatı', 'ingiliz-edebiyati', 'Birleşik Krallık''ın İngilizce yazan yazarlarının eserleri.'),
    ('Amerikan edebiyatı', 'amerikan-edebiyati', 'Amerika Birleşik Devletleri yazarlarının eserleri.'),
    ('Rus edebiyatı', 'rus-edebiyati', 'Rusça yazan yazarların eserleri.'),
    ('Fransız edebiyatı', 'fransiz-edebiyati', 'Fransızca yazan yazarların eserleri.'),
    ('Alman edebiyatı', 'alman-edebiyati', 'Almanca yazan yazarların eserleri; Prag''da Almanca yazan Franz Kafka da burada.'),
    ('Latin Amerika edebiyatı', 'latin-amerika-edebiyati', 'Latin Amerika ülkelerinin yazarlarının eserleri.'),
    ('İtalyan edebiyatı', 'italyan-edebiyati', 'İtalyanca yazan yazarların eserleri.'),
    ('Polonya edebiyatı', 'polonya-edebiyati', 'Lehçe yazan yazarların eserleri.'),
    ('Norveç edebiyatı', 'norvec-edebiyati', 'Norveççe yazan yazarların eserleri.'),
    ('Kanada edebiyatı', 'kanada-edebiyati', 'Kanadalı yazarların eserleri.'),
    ('Antik Yunan edebiyatı', 'antik-yunan-edebiyati', 'Antik Yunanca yazılmış eserler.')
ON CONFLICT DO NOTHING;

-- 2) Yazarın edebiyatı ve biyografisi. Edebiyat adresiyle bulunur: 1. adımda atlanan (yöneticinin
--    aynı adla ama başka adresle açtığı) edebiyata atama yapılmaz; o yazarların biyografisi de
--    yazılmaz (satır hiç eşleşmez).
UPDATE authors a
SET literature_id = COALESCE(a.literature_id, l.id),
    bio           = CASE WHEN a.bio = '' THEN v.bio ELSE a.bio END,
    updated_at    = now()
FROM (VALUES
    ('Ahmet Hamdi Tanpınar', 'turk-edebiyati', 'Türk şair, romancı, deneme yazarı ve edebiyat tarihçisi (1901–1962).'),
    ('Orhan Kemal', 'turk-edebiyati', 'Türk romancı (1914–1970).'),
    ('Orhan Pamuk', 'turk-edebiyati', 'Nobel ödüllü Türk romancı (d. 1952).'),
    ('Oğuz Atay', 'turk-edebiyati', 'Türk romancı (1934–1977).'),
    ('Reşat Nuri Güntekin', 'turk-edebiyati', 'Türk yazar (1889–1956).'),
    ('Sabahattin Ali', 'turk-edebiyati', 'Türk yazar ve gazeteci (1907–1948).'),
    ('Yakup Kadri Karaosmanoğlu', 'turk-edebiyati', 'Türk yazar ve diplomat (1889–1974).'),
    ('Yaşar Kemal', 'turk-edebiyati', 'Türk yazar ve şair (1923–2015).'),
    ('Yusuf Atılgan', 'turk-edebiyati', 'Türk romancı (1921–1989).'),
    ('Agatha Christie', 'ingiliz-edebiyati', 'İngiliz polisiye yazarı (1890–1976).'),
    ('Aldous Huxley', 'ingiliz-edebiyati', 'İngiliz yazar ve filozof (1894–1963).'),
    ('Anthony Burgess', 'ingiliz-edebiyati', 'İngiliz yazar ve besteci (1917–1993).'),
    ('Douglas Adams', 'ingiliz-edebiyati', 'İngiliz bilim kurgu ve mizah yazarı (1952–2001).'),
    ('George Orwell', 'ingiliz-edebiyati', 'İngiliz yazar ve gazeteci (1903–1950).'),
    ('J. R. R. Tolkien', 'ingiliz-edebiyati', 'İngiliz yazar ve filolog (1892–1973).'),
    ('Isaac Asimov', 'amerikan-edebiyati', 'Amerikalı yazar ve biyokimyacı (1920–1992).'),
    ('Frank Herbert', 'amerikan-edebiyati', 'Amerikalı yazar (1920–1986).'),
    ('Jack London', 'amerikan-edebiyati', 'Amerikalı yazar ve gazeteci (1876–1916).'),
    ('Ray Bradbury', 'amerikan-edebiyati', 'Amerikalı yazar ve senarist (1920–2012).'),
    ('Ursula K. Le Guin', 'amerikan-edebiyati', 'Amerikalı fantastik ve bilim kurgu yazarı (1929–2018).'),
    ('William Gibson', 'amerikan-edebiyati', 'Amerikalı-Kanadalı spekülatif kurgu yazarı (d. 1948).'),
    ('Fyodor Dostoyevski', 'rus-edebiyati', 'Rus romancı (1821–1881).'),
    ('Lev Tolstoy', 'rus-edebiyati', 'Rus yazar (1828–1910).'),
    ('Albert Camus', 'fransiz-edebiyati', 'Fransız yazar ve filozof (1913–1960).'),
    ('Antoine de Saint-Exupéry', 'fransiz-edebiyati', 'Fransız yazar ve havacı (1900–1944).'),
    ('Franz Kafka', 'alman-edebiyati', 'Praglı roman ve öykü yazarı (1883–1924).'),
    ('Friedrich Nietzsche', 'alman-edebiyati', 'Alman filozof, filolog ve şair (1844–1900).'),
    ('Gabriel García Márquez', 'latin-amerika-edebiyati', 'Nobel ödüllü Kolombiyalı yazar (1927–2014).'),
    ('Umberto Eco', 'italyan-edebiyati', 'İtalyan yazar ve filozof (1932–2016).'),
    ('Stanisław Lem', 'polonya-edebiyati', 'Polonyalı bilim kurgu yazarı (1921–2006).'),
    ('Jostein Gaarder', 'norvec-edebiyati', 'Norveçli yazar (d. 1952).'),
    ('Margaret Atwood', 'kanada-edebiyati', 'Kanadalı yazar ve şair (d. 1939).'),
    ('Platon', 'antik-yunan-edebiyati', 'Antik Yunan filozofu (MÖ 427–347).')
) AS v(name, literature, bio)
JOIN author_names an ON an.name_fold = search_fold(v.name)
JOIN literatures l ON l.slug = v.literature
WHERE a.id = an.author_id
  AND (a.literature_id IS NULL OR a.bio = '');
