/**
 * Complete organ / condition reference list supplied by Orkod.
 *
 * Source: "Liste des organes et des maladies associées" (French). Every organ,
 * condition and cross-reference in the supplied document is retained here,
 * including entries that are ambiguous or incomplete; those are flagged with a
 * `reviewNote` instead of being silently "corrected".
 *
 * This is educational reference material. It is not a diagnosis, and an
 * association below does NOT mean that an organ caused a condition.
 */

export type ConditionLang = 'fr' | 'en' | 'ar' | 'id';

export interface LocalizedText {
  fr: string;
  en: string;
  ar: string;
  id: string;
}

export interface ReferenceCondition extends LocalizedText {
  /** Set when the source wording is ambiguous or incomplete. */
  reviewNote?: LocalizedText;
}

export interface ReferenceOrgan {
  id: string;
  name: LocalizedText;
  /** Optional link to one of the seven selectable 3D anatomy organs. */
  anatomy?: AnatomyReference;
  conditions: ReferenceCondition[];
}

export type AnatomyReference =
  | 'brain'
  | 'lungs'
  | 'heart'
  | 'liver'
  | 'stomach'
  | 'intestines'
  | 'kidneys';

export interface ReferenceCategory {
  id: string;
  name: LocalizedText;
  /** Distinct accent hue per system so the section header and its cards
     read as one visual family at a glance (digestive warm, respiratory
     cool, nervous violet, etc.). */
  categoryColor: string;
  organs: ReferenceOrgan[];
}

const t = (fr: string, en: string, ar: string, id: string): LocalizedText => ({ fr, en, ar, id });

const c = (
  fr: string,
  en: string,
  ar: string,
  id: string,
  reviewNote?: LocalizedText
): ReferenceCondition => (reviewNote ? { fr, en, ar, id, reviewNote } : { fr, en, ar, id });

export const CONDITION_CATEGORIES: ReferenceCategory[] = [
  {
    id: 'digestive',
    name: t('Appareil digestif', 'Digestive system', 'الجهاز الهضمي', 'Sistem pencernaan'),
    categoryColor: '#2F6848',
    organs: [
      {
        id: 'bouche',
        name: t('Bouche', 'Mouth', 'الفم', 'Mulut'),
        conditions: [
          c('Aphtes', 'Canker sores', 'تقرحات الفم', 'Sariawan'),
          c('Herpès buccal', 'Oral herpes', 'هربس الفم', 'Herpes mulut'),
          c('Muguet', 'Oral thrush', 'السلاق الفموي', 'Kandidiasis mulut'),
          c('Mauvaise haleine', 'Bad breath', 'رائحة الفم الكريهة', 'Bau mulut'),
          c('Bouche sèche', 'Dry mouth', 'جفاف الفم', 'Mulut kering'),
          c(
            'Palais',
            'Palate',
            'الحنك',
            'Langit-langit mulut',
            t(
              "L'entrée source indique seulement « palais » ; elle est conservée telle quelle.",
              "The source entry only says “palate”; it is retained verbatim.",
              'المدخل الأصلي يذكر «الحنك» فقط؛ وقد أُبقي كما هو.',
              'Entri sumber hanya menyebut “langit-langit mulut”; dipertahankan apa adanya.'
            )
          ),
        ],
      },
      {
        id: 'dents',
        name: t('Dents', 'Teeth', 'الأسنان', 'Gigi'),
        conditions: [
          c('Carie dentaire', 'Tooth decay', 'تسوس الأسنان', 'Karies gigi'),
          c('Bruxisme', 'Bruxism', 'صرير الأسنان', 'Bruksisme'),
          c('Dent de sagesse incluse', 'Impacted wisdom tooth', 'ضرس العقل المنطمر', 'Gigi bungsu impaksi'),
          c('Déchaussement des dents', 'Loose teeth', 'تخلخل الأسنان', 'Gigi goyang'),
          c('Tartre', 'Tartar', 'الجير', 'Karang gigi'),
          c('Rage de dents', 'Toothache', 'ألم الأسنان', 'Sakit gigi'),
        ],
      },
      {
        id: 'gencives',
        name: t('Gencives', 'Gums', 'اللثة', 'Gusi'),
        conditions: [
          c('Gingivite', 'Gingivitis', 'التهاب اللثة', 'Gingivitis'),
          c('Gingivite aiguë', 'Acute gingivitis', 'التهاب لثة حاد', 'Gingivitis akut'),
          c('Saignements des gencives', 'Bleeding gums', 'نزيف اللثة', 'Gusi berdarah'),
          c('Pyorrhée', 'Pyorrhea', 'تقيح اللثة', 'Piorhea'),
        ],
      },
      {
        id: 'langue',
        name: t('Langue', 'Tongue', 'اللسان', 'Lidah'),
        conditions: [
          c('Cancer de la langue', 'Tongue cancer', 'سرطان اللسان', 'Kanker lidah'),
          c(
            'Herpès et troubles buccaux associés',
            'Herpes and associated oral disorders',
            'الهربس واضطرابات الفم المرتبطة به',
            'Herpes dan gangguan mulut terkait'
          ),
        ],
      },
      {
        id: 'oesophage',
        name: t('Œsophage', 'Esophagus', 'المريء', 'Esofagus'),
        conditions: [
          c('Cancer de l’œsophage', 'Esophageal cancer', 'سرطان المريء', 'Kanker esofagus'),
          c('Difficulté à avaler de travers', 'Difficulty swallowing', 'صعوبة البلع', 'Kesulitan menelan'),
        ],
      },
      {
        id: 'estomac',
        name: t('Estomac', 'Stomach', 'المعدة', 'Lambung'),
        anatomy: 'stomach',
        conditions: [
          c('Brûlures d’estomac', 'Heartburn', 'حرقة المعدة', 'Nyeri ulu hati'),
          c('Gastrite', 'Gastritis', 'التهاب المعدة', 'Gastritis'),
          c('Cancer de l’estomac', 'Stomach cancer', 'سرطان المعدة', 'Kanker lambung'),
          c('Ballonnements', 'Bloating', 'انتفاخ البطن', 'Kembung'),
          c('Indigestion', 'Indigestion', 'عسر الهضم', 'Gangguan pencernaan'),
        ],
      },
      {
        id: 'intestins',
        name: t('Intestins', 'Intestines', 'الأمعاء', 'Usus'),
        anatomy: 'intestines',
        conditions: [
          c('Maladie de Crohn', "Crohn's disease", 'مرض كرون', 'Penyakit Crohn'),
          c('Gastro-entérite', 'Gastroenteritis', 'التهاب المعدة والأمعاء', 'Gastroenteritis'),
          c('Diarrhée', 'Diarrhea', 'الإسهال', 'Diare'),
          c('Constipation', 'Constipation', 'الإمساك', 'Sembelit'),
          c('Dysenterie', 'Dysentery', 'الزحار', 'Disentri'),
          c('Diverticulite', 'Diverticulitis', 'التهاب الرتج', 'Divertikulitis'),
          c('Colite', 'Colitis', 'التهاب القولون', 'Kolitis'),
          c('Colite hémorragique', 'Hemorrhagic colitis', 'التهاب القولون النزفي', 'Kolitis hemoragik'),
          c('Coliques', 'Colic', 'مغص', 'Kolik'),
          c('Malabsorption intestinale', 'Intestinal malabsorption', 'سوء امتصاص الأمعاء', 'Malabsorpsi usus'),
        ],
      },
      {
        id: 'colon',
        name: t('Côlon', 'Colon', 'القولون', 'Kolon'),
        conditions: [
          c('Cancer du côlon', 'Colon cancer', 'سرطان القولون', 'Kanker kolon'),
          c('Colite', 'Colitis', 'التهاب القولون', 'Kolitis'),
          c('Colite hémorragique', 'Hemorrhagic colitis', 'التهاب القولون النزفي', 'Kolitis hemoragik'),
          c('Mucosités au côlon', 'Mucus in the colon', 'مخاط في القولون', 'Lendir di kolon'),
        ],
      },
      {
        id: 'intestin-grele',
        name: t('Intestin grêle', 'Small intestine', 'الأمعاء الدقيقة', 'Usus halus'),
        conditions: [
          c('Cancer de l’intestin grêle', 'Small intestine cancer', 'سرطان الأمعاء الدقيقة', 'Kanker usus halus'),
          c('Malabsorption intestinale', 'Intestinal malabsorption', 'سوء امتصاص الأمعاء', 'Malabsorpsi usus'),
        ],
      },
      {
        id: 'caecum',
        name: t('Cæcum', 'Cecum', 'الأعور', 'Sekum'),
        conditions: [c('Appendicite', 'Appendicitis', 'التهاب الزائدة الدودية', 'Apendisitis')],
      },
      {
        id: 'rectum',
        name: t('Rectum', 'Rectum', 'المستقيم', 'Rektum'),
        conditions: [c('Cancer du rectum', 'Rectal cancer', 'سرطان المستقيم', 'Kanker rektum')],
      },
      {
        id: 'anus',
        name: t('Anus', 'Anus', 'الشرج', 'Anus'),
        conditions: [
          c('Fissures anales', 'Anal fissures', 'شقوق شرجية', 'Fisura anus'),
          c('Fistules anales', 'Anal fistulas', 'نواسير شرجية', 'Fistula anus'),
          c('Démangeaisons anales', 'Anal itching', 'حكة شرجية', 'Gatal anus'),
        ],
      },
      {
        id: 'foie',
        name: t('Foie', 'Liver', 'الكبد', 'Hati'),
        anatomy: 'liver',
        conditions: [
          c('Abcès du foie', 'Liver abscess', 'خراج الكبد', 'Abses hati'),
          c('Cirrhose', 'Cirrhosis', 'تليف الكبد', 'Sirosis'),
          c('Congestion du foie', 'Liver congestion', 'احتقان الكبد', 'Kongesti hati'),
          c('Hépatite', 'Hepatitis', 'التهاب الكبد', 'Hepatitis'),
          c('Calculs biliaires', 'Gallstones', 'حصوات المرارة', 'Batu empedu'),
          c('Crise de foie', 'Liver crisis', 'أزمة الكبد', 'Krisis hati'),
        ],
      },
      {
        id: 'vesicule-biliaire',
        name: t(
          'Vésicule biliaire et voies biliaires',
          'Gallbladder and bile ducts',
          'المرارة والقنوات الصفراوية',
          'Kantung empedu dan saluran empedu'
        ),
        conditions: [
          c('Calculs biliaires', 'Gallstones', 'حصوات المرارة', 'Batu empedu'),
          c('Lithiase biliaire', 'Biliary lithiasis', 'تحصٍ صفراوي', 'Litiasis empedu'),
        ],
      },
      {
        id: 'pancreas',
        name: t('Pancréas', 'Pancreas', 'البنكرياس', 'Pankreas'),
        conditions: [
          c('Pancréatite', 'Pancreatitis', 'التهاب البنكرياس', 'Pankreatitis'),
          c(
            'Troubles associés au diabète et à l’hypoglycémie',
            'Disorders associated with diabetes and hypoglycemia',
            'اضطرابات مرتبطة بالسكري ونقص سكر الدم',
            'Gangguan terkait diabetes dan hipoglikemia'
          ),
        ],
      },
      {
        id: 'peritoine',
        name: t('Péritoine', 'Peritoneum', 'الصفاق', 'Peritoneum'),
        conditions: [c('Péritonite', 'Peritonitis', 'التهاب الصفاق', 'Peritonitis')],
      },
      {
        id: 'rate',
        name: t('Rate', 'Spleen', 'الطحال', 'Limpa'),
        conditions: [
          c(
            'Calculs biliaires mentionnés dans certains renvois de l’index',
            'Gallstones mentioned in some index cross-references',
            'حصوات المرارة مذكورة في بعض إحالات الفهرس',
            'Batu empedu disebut dalam beberapa rujukan indeks',
            t(
              "L'entrée source est un renvoi d’index, pas une maladie de la rate ; conservée telle quelle.",
              'The source entry is an index cross-reference, not a spleen disease; retained verbatim.',
              'المدخل الأصلي إحالة من الفهرس وليس مرضاً في الطحال؛ أُبقي كما هو.',
              'Entri sumber adalah rujukan indeks, bukan penyakit limpa; dipertahankan apa adanya.'
            )
          ),
        ],
      },
    ],
  },
  {
    id: 'respiratory',
    name: t(
      'Appareil respiratoire et ORL',
      'Respiratory system and ENT',
      'الجهاز التنفسي والأنف والأذن والحنجرة',
      'Sistem pernapasan dan THT'
    ),
    categoryColor: '#3D8B8E',
    organs: [
      {
        id: 'nez',
        name: t('Nez', 'Nose', 'الأنف', 'Hidung'),
        conditions: [
          c('Congestion nasale', 'Nasal congestion', 'احتقان الأنف', 'Hidung tersumbat'),
          c('Éternuements', 'Sneezing', 'العطس', 'Bersin'),
          c('Saignements de nez', 'Nosebleeds', 'نزيف الأنف', 'Mimisan'),
          c('Polype de Killian', 'Killian polyp', 'سلائل كيليان', 'Polip Killian'),
          c('Sinusite', 'Sinusitis', 'التهاب الجيوب الأنفية', 'Sinusitis'),
          c('Nez qui coule dans la gorge', 'Postnasal drip', 'سيلان الأنف إلى الحلق', 'Lendir dari hidung ke tenggorokan'),
        ],
      },
      {
        id: 'sinus',
        name: t('Sinus', 'Sinuses', 'الجيوب الأنفية', 'Sinus'),
        conditions: [c('Sinusite', 'Sinusitis', 'التهاب الجيوب الأنفية', 'Sinusitis')],
      },
      {
        id: 'bronches',
        name: t('Bronches', 'Bronchi', 'الشعب الهوائية', 'Bronkus'),
        conditions: [
          c('Bronchite', 'Bronchitis', 'التهاب الشعب الهوائية', 'Bronkitis'),
          c('Bronchite aiguë', 'Acute bronchitis', 'التهاب شعبي حاد', 'Bronkitis akut'),
          c('Bronchopneumonie', 'Bronchopneumonia', 'التهاب رئوي شعبي', 'Bronkopneumonia'),
          c('Cancer des bronches', 'Bronchial cancer', 'سرطان الشعب الهوائية', 'Kanker bronkus'),
        ],
      },
      {
        id: 'poumons',
        name: t('Poumons', 'Lungs', 'الرئتان', 'Paru-paru'),
        anatomy: 'lungs',
        conditions: [
          c('Asthme', 'Asthma', 'الربو', 'Asma'),
          c('Emphysème pulmonaire', 'Pulmonary emphysema', 'انتفاخ الرئة', 'Emfisema paru'),
          c('Cancer des poumons', 'Lung cancer', 'سرطان الرئة', 'Kanker paru-paru'),
          c('Congestion pulmonaire', 'Pulmonary congestion', 'احتقان الرئة', 'Kongesti paru'),
          c('Maladie des légionnaires', "Legionnaires' disease", 'داء الفيالقة', 'Penyakit Legionnaires'),
          c('Mucoviscidose', 'Cystic fibrosis', 'التليف الكيسي', 'Fibrosis kistik'),
        ],
      },
      {
        id: 'trachee',
        name: t('Trachée', 'Trachea', 'القصبة الهوائية', 'Trakea'),
        conditions: [c('Trachéite', 'Tracheitis', 'التهاب القصبة الهوائية', 'Trakeitis')],
      },
      {
        id: 'gorge',
        name: t('Gorge', 'Throat', 'الحلق', 'Tenggorokan'),
        conditions: [
          c('Pharyngite', 'Pharyngitis', 'التهاب البلعوم', 'Faringitis'),
          c('Mal de gorge', 'Sore throat', 'التهاب الحلق', 'Sakit tenggorokan'),
          c('Chat dans la gorge', 'Globus sensation', 'الشعور بكتلة في الحلق', 'Sensasi benda di tenggorokan'),
          c('Muguet', 'Oral thrush', 'السلاق الفموي', 'Kandidiasis mulut'),
          c('Diphtérie', 'Diphtheria', 'الدفتيريا', 'Difteri'),
        ],
      },
      {
        id: 'pharynx',
        name: t('Pharynx', 'Pharynx', 'البلعوم', 'Faring'),
        conditions: [c('Cancer du pharynx', 'Pharyngeal cancer', 'سرطان البلعوم', 'Kanker faring')],
      },
      {
        id: 'larynx',
        name: t('Larynx', 'Larynx', 'الحنجرة', 'Laring'),
        conditions: [
          c('Laryngite', 'Laryngitis', 'التهاب الحنجرة', 'Laringitis'),
          c('Cancer du larynx', 'Laryngeal cancer', 'سرطان الحنجرة', 'Kanker laring'),
        ],
      },
      {
        id: 'cordes-vocales',
        name: t('Cordes vocales', 'Vocal cords', 'الحبال الصوتية', 'Pita suara'),
        conditions: [
          c('Enrouement', 'Hoarseness', 'بحة الصوت', 'Suara serak'),
          c('Laryngite', 'Laryngitis', 'التهاب الحنجرة', 'Laringitis'),
        ],
      },
      {
        id: 'oreilles',
        name: t('Oreilles', 'Ears', 'الأذنان', 'Telinga'),
        conditions: [
          c('Acouphènes', 'Tinnitus', 'طنين الأذن', 'Tinitus'),
          c('Bourdonnements d’oreilles', 'Ear ringing', 'طنين الأذنين', 'Telinga berdenging'),
          c('Otite', 'Ear infection', 'التهاب الأذن', 'Infeksi telinga'),
          c('Surdité', 'Deafness', 'الصمم', 'Tuli'),
          c('Maladie de Ménière', "Ménière's disease", 'داء مينيير', 'Penyakit Ménière'),
        ],
      },
      {
        id: 'glandes-salivaires',
        name: t('Glandes salivaires', 'Salivary glands', 'الغدد اللعابية', 'Kelenjar ludah'),
        conditions: [
          c('Oreillons', 'Mumps', 'النكاف', 'Gondongan'),
          c('Troubles de la salivation', 'Salivation disorders', 'اضطرابات إفراز اللعاب', 'Gangguan air liur'),
        ],
      },
      {
        id: 'voies-respiratoires',
        name: t('Voies respiratoires', 'Respiratory tract', 'المسالك التنفسية', 'Saluran pernapasan'),
        conditions: [
          c('Asphyxie', 'Asphyxia', 'الاختناق', 'Asfiksia'),
          c('Étouffements', 'Choking', 'الاختناق', 'Tersedak'),
          c('Troubles respiratoires', 'Respiratory disorders', 'اضطرابات التنفس', 'Gangguan pernapasan'),
        ],
      },
    ],
  },
  {
    id: 'circulation',
    name: t(
      'Cœur, sang et circulation',
      'Heart, blood and circulation',
      'القلب والدم والدورة الدموية',
      'Jantung, darah, dan peredaran darah'
    ),
    categoryColor: '#C0404A',
    organs: [
      {
        id: 'coeur',
        name: t('Cœur', 'Heart', 'القلب', 'Jantung'),
        anatomy: 'heart',
        conditions: [
          c('Angine de poitrine', 'Angina pectoris', 'الذبحة الصدرية', 'Angina pektoris'),
          c('Arythmie cardiaque', 'Cardiac arrhythmia', 'عدم انتظام ضربات القلب', 'Aritmia jantung'),
          c('Infarctus du myocarde', 'Myocardial infarction', 'احتشاء عضلة القلب', 'Infark miokard'),
          c('Myocardite', 'Myocarditis', 'التهاب عضلة القلب', 'Miokarditis'),
          c('Péricardite', 'Pericarditis', 'التهاب التامور', 'Perikarditis'),
          c('Tachycardie', 'Tachycardia', 'تسرع القلب', 'Takikardia'),
          c('Thrombose coronarienne', 'Coronary thrombosis', 'تجلط الشريان التاجي', 'Trombosis koroner'),
          c('Palpitations', 'Palpitations', 'خفقان القلب', 'Palpitasi'),
        ],
      },
      {
        id: 'arteres',
        name: t('Artères', 'Arteries', 'الشرايين', 'Arteri'),
        conditions: [
          c('Embolie artérielle', 'Arterial embolism', 'انسداد شرياني', 'Emboli arteri'),
          c('Athérosclérose', 'Atherosclerosis', 'تصلب الشرايين', 'Aterosklerosis'),
          c('Artériosclérose', 'Arteriosclerosis', 'تصلب الشرايين', 'Arteriosklerosis'),
        ],
      },
      {
        id: 'veines',
        name: t('Veines', 'Veins', 'الأوردة', 'Vena'),
        conditions: [
          c('Phlébite', 'Phlebitis', 'التهاب الوريد', 'Flebitis'),
          c('Thrombose', 'Thrombosis', 'تجلط الدم', 'Trombosis'),
          c('Varices', 'Varicose veins', 'الدوالي', 'Varises'),
        ],
      },
      {
        id: 'sang',
        name: t('Sang', 'Blood', 'الدم', 'Darah'),
        conditions: [
          c('Anémie', 'Anemia', 'فقر الدم', 'Anemia'),
          c('Leucopénie', 'Leukopenia', 'نقص الكريات البيضاء', 'Leukopenia'),
          c('Leucémie', 'Leukemia', 'سرطان الدم', 'Leukemia'),
          c('Diabète', 'Diabetes', 'السكري', 'Diabetes'),
          c('Hypoglycémie', 'Hypoglycemia', 'نقص سكر الدم', 'Hipoglikemia'),
          c('Cholestérol', 'High cholesterol', 'ارتفاع الكوليسترول', 'Kolesterol tinggi'),
          c('Septicémie', 'Sepsis', 'الإنتان', 'Sepsis'),
          c('Mononucléose infectieuse', 'Infectious mononucleosis', 'كثرة الوحيدات العدوائية', 'Mononukleosis infeksiosa'),
          c('Saignements', 'Bleeding', 'النزيف', 'Perdarahan'),
        ],
      },
      {
        id: 'coagulation',
        name: t('Coagulation sanguine', 'Blood coagulation', 'تخثر الدم', 'Pembekuan darah'),
        conditions: [
          c('Caillots', 'Clots', 'الجلطات', 'Gumpalan darah'),
          c('Thrombose', 'Thrombosis', 'تجلط الدم', 'Trombosis'),
          c('Coagulation déficiente', 'Coagulation deficiency', 'نقص التخثر', 'Gangguan pembekuan darah'),
        ],
      },
      {
        id: 'ganglions-lymphatiques',
        name: t('Ganglions lymphatiques', 'Lymph nodes', 'العقد اللمفية', 'Kelenjar getah bening'),
        conditions: [
          c('Adénite', 'Adenitis', 'التهاب الغدد اللمفية', 'Adenitis'),
          c('Adénopathie', 'Adenopathy', 'اعتلال العقد اللمفية', 'Adenopati'),
          c('Lymphome', 'Lymphoma', 'اللمفوما', 'Limfoma'),
          c('Maladie de Hodgkin', "Hodgkin's disease", 'داء هودجكين', 'Penyakit Hodgkin'),
          c('Cancer des ganglions', 'Lymph node cancer', 'سرطان الغدد اللمفية', 'Kanker kelenjar getah bening'),
        ],
      },
      {
        id: 'systeme-lymphatique',
        name: t('Système lymphatique', 'Lymphatic system', 'الجهاز اللمفي', 'Sistem limfatik'),
        conditions: [
          c('Troubles de la lymphe', 'Lymphatic disorders', 'اضطرابات اللمف', 'Gangguan limfatik'),
          c('Infections', 'Infections', 'العدوى', 'Infeksi'),
          c('Inflammations', 'Inflammations', 'الالتهابات', 'Peradangan'),
        ],
      },
      {
        id: 'systeme-immunitaire',
        name: t('Système immunitaire', 'Immune system', 'الجهاز المناعي', 'Sistem kekebalan'),
        conditions: [
          c('Maladies auto-immunes', 'Autoimmune diseases', 'أمراض المناعة الذاتية', 'Penyakit autoimun'),
          c('Maladies immunitaires', 'Immune disorders', 'اضطرابات المناعة', 'Gangguan imun'),
          c('Troubles associés au sida', 'AIDS-related disorders', 'اضطرابات مرتبطة بالإيدز', 'Gangguan terkait AIDS'),
        ],
      },
    ],
  },
  {
    id: 'nervous',
    name: t(
      'Cerveau et système nerveux',
      'Brain and nervous system',
      'الدماغ والجهاز العصبي',
      'Otak dan sistem saraf'
    ),
    categoryColor: '#7B5EA7',
    organs: [
      {
        id: 'cerveau',
        name: t('Cerveau', 'Brain', 'الدماغ', 'Otak'),
        anatomy: 'brain',
        conditions: [
          c('Abcès cérébral', 'Brain abscess', 'خراج الدماغ', 'Abses otak'),
          c('Tumeur cérébrale', 'Brain tumor', 'ورم الدماغ', 'Tumor otak'),
          c('AVC', 'Stroke', 'السكتة الدماغية', 'Stroke'),
          c('Apoplexie', 'Apoplexy', 'السكتة', 'Apopleksi'),
          c('Commotion cérébrale', 'Concussion', 'ارتجاج الدماغ', 'Gegar otak'),
          c('Congestion cérébrale', 'Cerebral congestion', 'احتقان الدماغ', 'Kongesti otak'),
          c('Encéphalite', 'Encephalitis', 'التهاب الدماغ', 'Ensefalitis'),
          c('Épilepsie', 'Epilepsy', 'الصرع', 'Epilepsi'),
          c('Hydrocéphalie', 'Hydrocephalus', 'استسقاء الدماغ', 'Hidrosefalus'),
          c('Méningite', 'Meningitis', 'التهاب السحايا', 'Meningitis'),
          c('Paralysie cérébrale', 'Cerebral palsy', 'الشلل الدماغي', 'Cerebral palsy'),
          c('Maladie de Parkinson', "Parkinson's disease", 'داء باركنسون', 'Penyakit Parkinson'),
          c('Syncope', 'Syncope', 'الإغماء', 'Sinkop'),
        ],
      },
      {
        id: 'cerveau-memoire',
        name: t('Cerveau et mémoire', 'Brain and memory', 'الدماغ والذاكرة', 'Otak dan memori'),
        conditions: [
          c('Maladie d’Alzheimer', "Alzheimer's disease", 'داء ألزهايمر', 'Penyakit Alzheimer'),
          c('Amnésie', 'Amnesia', 'فقدان الذاكرة', 'Amnesia'),
          c('Troubles de la mémoire', 'Memory disorders', 'اضطرابات الذاكرة', 'Gangguan memori'),
        ],
      },
      {
        id: 'systeme-nerveux',
        name: t('Système nerveux', 'Nervous system', 'الجهاز العصبي', 'Sistem saraf'),
        conditions: [
          c('Neuropathie', 'Neuropathy', 'اعتلال الأعصاب', 'Neuropati'),
          c('Névrose', 'Neurosis', 'العصاب', 'Neurosis'),
          c('Compulsion nerveuse', 'Nervous compulsion', 'وسواس عصبي', 'Kompulsi saraf'),
        ],
      },
      {
        id: 'nerfs',
        name: t('Nerfs', 'Nerves', 'الأعصاب', 'Saraf'),
        conditions: [
          c('Névralgie', 'Neuralgia', 'ألم عصبي', 'Neuralgia'),
          c('Névrite', 'Neuritis', 'التهاب العصب', 'Neuritis'),
        ],
      },
      {
        id: 'nerf-sciatique',
        name: t('Nerf sciatique', 'Sciatic nerve', 'العصب الوركي', 'Saraf sciatic'),
        conditions: [c('Sciatique', 'Sciatica', 'عرق النسا', 'Iskia')],
      },
      {
        id: 'moelle-epiniere',
        name: t('Moelle épinière', 'Spinal cord', 'النخاع الشوكي', 'Sumsum tulang belakang'),
        conditions: [
          c(
            'Sclérose en plaques et troubles associés',
            'Multiple sclerosis and associated disorders',
            'التصلب المتعدد والاضطرابات المرتبطة به',
            'Sklerosis multipel dan gangguan terkait'
          ),
        ],
      },
      {
        id: 'muscles',
        name: t('Muscles', 'Muscles', 'العضلات', 'Otot'),
        conditions: [
          c('Convulsions', 'Convulsions', 'التشنجات', 'Kejang'),
          c('Dystrophie musculaire', 'Muscular dystrophy', 'الحثل العضلي', 'Distrofi otot'),
          c('Fibromatose', 'Fibromatosis', 'الورم الليفي', 'Fibromatosis'),
          c('Myasthénie', 'Myasthenia', 'الوهن العضلي', 'Miastenia'),
          c('Myopathie', 'Myopathy', 'اعتلال عضلي', 'Miopati'),
          c('Myosite', 'Myositis', 'التهاب العضلات', 'Miositis'),
          c('Tétanos', 'Tetanus', 'الكزاز', 'Tetanus'),
          c('Trismus', 'Trismus', 'التكزز الفكي', 'Trismus'),
        ],
      },
      {
        id: 'equilibre',
        name: t('Équilibre', 'Balance', 'التوازن', 'Keseimbangan'),
        conditions: [
          c('Ataxie', 'Ataxia', 'الرنح', 'Ataksia'),
          c('Étourdissements', 'Dizziness', 'الدوخة', 'Pusing'),
          c('Perte d’équilibre', 'Loss of balance', 'فقدان التوازن', 'Kehilangan keseimbangan'),
          c('Vertiges', 'Vertigo', 'الدوار', 'Vertigo'),
        ],
      },
    ],
  },
  {
    id: 'urinary',
    name: t('Appareil urinaire', 'Urinary system', 'الجهاز البولي', 'Sistem kemih'),
    categoryColor: '#4A8FC0',
    organs: [
      {
        id: 'reins',
        name: t('Reins', 'Kidneys', 'الكلى', 'Ginjal'),
        anatomy: 'kidneys',
        conditions: [
          c('Anurie', 'Anuria', 'انقطاع البول', 'Anuria'),
          c('Néphrite', 'Nephritis', 'التهاب الكلى', 'Nefritis'),
          c('Néphrite chronique', 'Chronic nephritis', 'التهاب كلى مزمن', 'Nefritis kronis'),
          c('Néphropathie', 'Nephropathy', 'اعتلال الكلى', 'Nefropati'),
          c('Calculs rénaux', 'Kidney stones', 'حصى الكلى', 'Batu ginjal'),
        ],
      },
      {
        id: 'voies-urinaires',
        name: t('Voies urinaires', 'Urinary tract', 'المسالك البولية', 'Saluran kemih'),
        conditions: [
          c('Lithiase urinaire', 'Urinary lithiasis', 'تحصٍ بولي', 'Litiasis urinaria'),
          c('Calculs rénaux', 'Kidney stones', 'حصى الكلى', 'Batu ginjal'),
        ],
      },
      {
        id: 'vessie',
        name: t('Vessie', 'Bladder', 'المثانة', 'Kandung kemih'),
        conditions: [c('Cystite', 'Cystitis', 'التهاب المثانة', 'Sistitis')],
      },
      {
        id: 'plancher-pelvien',
        name: t('Plancher pelvien', 'Pelvic floor', 'قاع الحوض', 'Dasar panggul'),
        conditions: [
          c('Cystocèle', 'Cystocele', 'تدلي المثانة', 'Sistokel'),
          c('Prolapsus', 'Prolapse', 'تدلي الأعضاء', 'Prolaps'),
        ],
      },
    ],
  },
  {
    id: 'skin',
    name: t('Peau, cheveux et ongles', 'Skin, hair and nails', 'الجلد والشعر والأظافر', 'Kulit, rambut, dan kuku'),
    categoryColor: '#8D6E63',
    organs: [
      {
        id: 'peau',
        name: t('Peau', 'Skin', 'الجلد', 'Kulit'),
        conditions: [
          c('Acné', 'Acne', 'حب الشباب', 'Jerawat'),
          c('Acné rosacée', 'Rosacea', 'الوردية', 'Rosacea'),
          c('Couperose', 'Couperose', 'الشعيرات الدموية الظاهرة', 'Couperose'),
          c('Acrodermatite', 'Acrodermatitis', 'التهاب جلد الأطراف', 'Akrodermatitis'),
          c('Acrokératose', 'Acrokeratosis', 'تقرن الأطراف', 'Akrokeratosis'),
          c('Albinisme', 'Albinism', 'المهق', 'Albinisme'),
          c('Ampoules', 'Blisters', 'البثور', 'Lepuh'),
          c('Anthrax', 'Anthrax', 'الجمرة الخبيثة', 'Antraks'),
          c('Bleus', 'Bruises', 'الكدمات', 'Memar'),
          c('Boutons', 'Pimples', 'البثور', 'Jerawat kecil'),
          c('Callosités', 'Calluses', 'الثفنات', 'Kapalan'),
          c('Cicatrices', 'Scars', 'الندبات', 'Bekas luka'),
          c('Démangeaisons', 'Itching', 'الحكة', 'Gatal'),
          c('Dermatite', 'Dermatitis', 'التهاب الجلد', 'Dermatitis'),
          c('Dermite séborrhéique', 'Seborrheic dermatitis', 'التهاب الجلد الدهني', 'Dermatitis seboroik'),
          c('Eczéma', 'Eczema', 'الأكزيما', 'Eksim'),
          c('Engelures', 'Chilblains', 'تشقق الجلد من البرد', 'Chilblains'),
          c('Épidermite', 'Epidermitis', 'التهاب البشرة', 'Epidermitis'),
          c('Furoncles', 'Boils', 'الدمامل', 'Bisul'),
          c('Gale', 'Scabies', 'الجرب', 'Kudis'),
          c('Gerçures', 'Chapped skin', 'تشقق الجلد', 'Kulit pecah-pecah'),
          c('Impétigo', 'Impetigo', 'القوباء', 'Impetigo'),
          c('Kératose', 'Keratosis', 'التقرن', 'Keratosis'),
          c('Leucodermie', 'Leukoderma', 'ابيضاض الجلد', 'Leukoderma'),
          c('Lipome', 'Lipoma', 'الورم الشحمي', 'Lipoma'),
          c('Lupus', 'Lupus', 'الذئبة', 'Lupus'),
          c('Mélanome malin', 'Malignant melanoma', 'الورم الميلانيني الخبيث', 'Melanoma maligna'),
          c('Points noirs', 'Blackheads', 'الرؤوس السوداء', 'Komedo'),
          c('Psoriasis', 'Psoriasis', 'الصدفية', 'Psoriasis'),
          c('Sclérodermie', 'Scleroderma', 'تصلب الجلد', 'Skleroderma'),
          c('Taches de vin', 'Port-wine stains', 'الوحمات النبيذية', 'Naevus flammeus'),
          c('Urticaire', 'Hives', 'الأرتيكاريا', 'Urtikaria'),
          c('Vergetures', 'Stretch marks', 'علامات التمدد', 'Stretch mark'),
          c('Verrues', 'Warts', 'الثآليل', 'Kutil'),
          c('Vitiligo', 'Vitiligo', 'البهاق', 'Vitiligo'),
          c('Zona', 'Shingles', 'الحزام الناري', 'Herpes zoster'),
        ],
      },
      {
        id: 'cheveux',
        name: t('Cheveux', 'Hair', 'الشعر', 'Rambut'),
        conditions: [
          c('Calvitie', 'Baldness', 'الصلع', 'Kebotakan'),
          c('Pelade', 'Alopecia areata', 'الثعلبة', 'Alopecia areata'),
          c('Perte de cheveux', 'Hair loss', 'تساقط الشعر', 'Kerontokan rambut'),
          c('Teigne', 'Ringworm', 'القوباء الحلقية', 'Kurap'),
        ],
      },
      {
        id: 'cuir-chevelu',
        name: t('Cuir chevelu', 'Scalp', 'فروة الرأس', 'Kulit kepala'),
        conditions: [
          c('Teigne', 'Ringworm', 'القوباء الحلقية', 'Kurap'),
          c('Pellicules', 'Dandruff', 'قشرة الرأس', 'Ketombe'),
          c('Démangeaisons', 'Itching', 'الحكة', 'Gatal'),
        ],
      },
      {
        id: 'ongles',
        name: t('Ongles', 'Nails', 'الأظافر', 'Kuku'),
        conditions: [
          c('Ongle incarné', 'Ingrown nail', 'الظفر الناشب', 'Kuku tumbuh ke dalam'),
          c('Ongles jaunes', 'Yellow nails', 'الأظافر الصفراء', 'Kuku kuning'),
          c('Ongles mous et cassants', 'Soft and brittle nails', 'أظافر لينة وهشة', 'Kuku lembut dan rapuh'),
          c('Se ronger les ongles', 'Nail biting', 'قضم الأظافر', 'Menggigit kuku'),
        ],
      },
      {
        id: 'paupieres',
        name: t('Paupières', 'Eyelids', 'الجفون', 'Kelopak mata'),
        conditions: [
          c('Chalazion', 'Chalazion', 'البردة', 'Kalazion'),
          c(
            'Troubles du clignement des paupières',
            'Eyelid blinking disorders',
            'اضطرابات رمش الجفون',
            'Gangguan berkedip kelopak mata'
          ),
        ],
      },
      {
        id: 'tissu-sous-cutané',
        name: t('Tissu sous-cutané', 'Subcutaneous tissue', 'الأنسجة تحت الجلد', 'Jaringan subkutan'),
        conditions: [
          c('Cellulite', 'Cellulite', 'السيلوليت', 'Selulit'),
          c('Lipome', 'Lipoma', 'الورم الشحمي', 'Lipoma'),
        ],
      },
    ],
  },
  {
    id: 'eyes',
    name: t('Yeux', 'Eyes', 'العيون', 'Mata'),
    categoryColor: '#6D4C41',
    organs: [
      {
        id: 'yeux',
        name: t('Yeux', 'Eyes', 'العيون', 'Mata'),
        conditions: [
          c('Astigmatisme', 'Astigmatism', 'اللابؤرية', 'Astigmatisme'),
          c('Cataracte', 'Cataract', 'إعتام عدسة العين', 'Katarak'),
          c('Cécité', 'Blindness', 'العمى', 'Kebutaan'),
          c('Conjonctivite', 'Conjunctivitis', 'التهاب الملتحمة', 'Konjungtivitis'),
          c('Daltonisme', 'Color blindness', 'عمى الألوان', 'Buta warna'),
          c('Myopie', 'Myopia', 'قصر النظر', 'Miopia'),
          c('Nystagmus', 'Nystagmus', 'رأرأة العين', 'Nistagmus'),
          c('Strabisme', 'Strabismus', 'الحول', 'Strabismus'),
        ],
      },
      {
        id: 'retine',
        name: t('Rétine', 'Retina', 'الشبكية', 'Retina'),
        conditions: [
          c('Commotion de la rétine', 'Retinal concussion', 'ارتجاج الشبكية', 'Gegar retina'),
          c('Rétinite pigmentaire', 'Retinitis pigmentosa', 'التهاب الشبكية الصباغي', 'Retinitis pigmentosa'),
        ],
      },
      {
        id: 'nerf-optique',
        name: t('Nerf optique', 'Optic nerve', 'العصب البصري', 'Saraf optik'),
        conditions: [
          c('Névrite du nerf optique', 'Optic neuritis', 'التهاب العصب البصري', 'Neuritis optik'),
        ],
      },
      {
        id: 'paupieres',
        name: t('Paupières', 'Eyelids', 'الجفون', 'Kelopak mata'),
        conditions: [
          c('Chalazion', 'Chalazion', 'البردة', 'Kalazion'),
          c('Troubles du clignement', 'Eyelid blinking disorders', 'اضطرابات رمش الجفون', 'Gangguan berkedip'),
        ],
      },
    ],
  },
  {
    id: 'musculoskeletal',
    name: t(
      'Os, articulations et colonne vertébrale',
      'Bones, joints and spine',
      'العظام والمفاصل والعمود الفقري',
      'Tulang, sendi, dan tulang belakang'
    ),
    categoryColor: '#D4915B',
    organs: [
      {
        id: 'os',
        name: t('Os', 'Bones', 'العظام', 'Tulang'),
        conditions: [
          c('Fractures', 'Fractures', 'الكسور', 'Patah tulang'),
          c('Dislocation', 'Dislocation', 'خلع', 'Dislokasi'),
          c('Ostéomyélite', 'Osteomyelitis', 'التهاب العظم والنقي', 'Osteomielitis'),
          c('Ostéoporose', 'Osteoporosis', 'هشاشة العظام', 'Osteoporosis'),
          c('Acromégalie', 'Acromegaly', 'ضخامة الأطراف', 'Akromegali'),
          c('Sarcome d’Ewing', 'Ewing sarcoma', 'ساركومة إوينغ', 'Sarkoma Ewing'),
        ],
      },
      {
        id: 'colonne-vertebrale',
        name: t('Colonne vertébrale', 'Spine', 'العمود الفقري', 'Tulang belakang'),
        conditions: [
          c('Cyphose', 'Kyphosis', 'الحداب', 'Kifosis'),
          c('Lordose', 'Lordosis', 'القعس', 'Lordosis'),
          c('Scoliose', 'Scoliosis', 'الجنف', 'Skoliosis'),
          c('Disque déplacé', 'Slipped disc', 'انزلاق الغضروف', 'Disk bergeser'),
          c('Hernie discale', 'Herniated disc', 'فتق الغضروف', 'Hernia diskus'),
        ],
      },
      {
        id: 'dos',
        name: t('Dos', 'Back', 'الظهر', 'Punggung'),
        conditions: [
          c('Lombago', 'Lumbago', 'ألم أسفل الظهر الحاد', 'Lumbago'),
          c('Lombalgie', 'Low back pain', 'ألم أسفل الظهر', 'Nyeri punggung bawah'),
          c(
            'Douleurs du haut, du milieu et du bas du dos',
            'Upper, middle and lower back pain',
            'آلام أعلى ووسط وأسفل الظهر',
            'Nyeri punggung atas, tengah, dan bawah'
          ),
        ],
      },
      {
        id: 'cou',
        name: t('Cou', 'Neck', 'الرقبة', 'Leher'),
        conditions: [
          c('Torticolis', 'Torticollis', 'الصعر', 'Tortikolis'),
          c('Raideur de la nuque', 'Neck stiffness', 'تيبس الرقبة', 'Leher kaku'),
        ],
      },
      {
        id: 'clavicule',
        name: t('Clavicule', 'Collarbone', 'الترقوة', 'Tulang selangka'),
        conditions: [
          c('Fracture', 'Fracture', 'كسر', 'Patah tulang'),
          c('Douleur', 'Pain', 'ألم', 'Nyeri'),
        ],
      },
      {
        id: 'coccyx',
        name: t('Coccyx', 'Coccyx', 'العصعص', 'Tulang ekor'),
        conditions: [c('Douleurs du coccyx', 'Coccyx pain', 'آلام العصعص', 'Nyeri tulang ekor')],
      },
      {
        id: 'articulations',
        name: t('Articulations', 'Joints', 'المفاصل', 'Sendi'),
        conditions: [
          c('Arthrite', 'Arthritis', 'التهاب المفاصل', 'Artritis'),
          c('Arthrose', 'Osteoarthritis', 'الفصال العظمي', 'Osteoartritis'),
          c(
            'Polyarthrite rhumatoïde',
            'Rheumatoid arthritis',
            'التهاب المفاصل الروماتويدي',
            'Artritis reumatoid'
          ),
          c('Entorse', 'Sprain', 'التواء', 'Keseleo'),
          c('Foulure', 'Strain', 'تمزق عضلي', 'Terkilir'),
          c('Bursite', 'Bursitis', 'التهاب الجراب', 'Bursitis'),
        ],
      },
      {
        id: 'genoux',
        name: t('Genoux', 'Knees', 'الركب', 'Lutut'),
        conditions: [
          c('Troubles du ménisque', 'Meniscus disorders', 'اضطرابات الغضروف الهلالي', 'Gangguan meniskus'),
          c('Douleurs articulaires', 'Joint pain', 'آلام المفاصل', 'Nyeri sendi'),
        ],
      },
      {
        id: 'pieds',
        name: t('Pieds', 'Feet', 'القدمان', 'Kaki'),
        conditions: [
          c('Pied d’athlète', "Athlete's foot", 'قدم الرياضي', 'Kutu air'),
          c('Mycose', 'Fungal infection', 'فطريات', 'Infeksi jamur'),
          c('Verrues plantaires', 'Plantar warts', 'الثآليل الأخمصية', 'Kutil telapak kaki'),
          c('Durillons', 'Calluses', 'الثفنات', 'Kapalan'),
          c('Cors', 'Corns', 'مسمار القدم', 'Mata ikan'),
          c('Épine calcanéenne', 'Heel spur', 'مسمار العظم', 'Taji tumit'),
        ],
      },
      {
        id: 'mains',
        name: t('Mains', 'Hands', 'اليدان', 'Tangan'),
        conditions: [
          c('Arthrose des mains', 'Hand osteoarthritis', 'الفصال العظمي في اليدين', 'Osteoartritis tangan'),
          c('Maladie de Dupuytren', "Dupuytren's disease", 'داء دوبويترين', 'Penyakit Dupuytren'),
        ],
      },
      {
        id: 'poignet',
        name: t('Poignet', 'Wrist', 'الرسغ', 'Pergelangan tangan'),
        conditions: [
          c('Syndrome du canal carpien', 'Carpal tunnel syndrome', 'متلازمة النفق الرسغي', 'Sindrom terowongan karpal'),
        ],
      },
      {
        id: 'coudes',
        name: t('Coudes', 'Elbows', 'المرفقان', 'Siku'),
        conditions: [c('Épicondylite', 'Epicondylitis', 'التهاب اللقيمة', 'Epikondilitis')],
      },
      {
        id: 'chevilles',
        name: t('Chevilles', 'Ankles', 'الكاحلان', 'Pergelangan kaki'),
        conditions: [
          c('Troubles articulaires', 'Joint disorders', 'اضطرابات المفاصل', 'Gangguan sendi'),
        ],
      },
      {
        id: 'muscles-tendons',
        name: t('Muscles et tendons', 'Muscles and tendons', 'العضلات والأوتار', 'Otot dan tendon'),
        conditions: [
          c('Myosite', 'Myositis', 'التهاب العضلات', 'Miositis'),
          c('Dystrophie musculaire', 'Muscular dystrophy', 'الحثل العضلي', 'Distrofi otot'),
          c('Myopathie', 'Myopathy', 'اعتلال عضلي', 'Miopati'),
          c('Fibromatose', 'Fibromatosis', 'الورم الليفي', 'Fibromatosis'),
          c('Bursite', 'Bursitis', 'التهاب الجراب', 'Bursitis'),
        ],
      },
    ],
  },
  {
    id: 'reproductive',
    name: t('Appareil reproducteur', 'Reproductive system', 'الجهاز التناسلي', 'Sistem reproduksi'),
    categoryColor: '#C060A0',
    organs: [
      {
        id: 'seins',
        name: t('Seins', 'Breasts', 'الثديان', 'Payudara'),
        conditions: [
          c('Cancer du sein', 'Breast cancer', 'سرطان الثدي', 'Kanker payudara'),
          c('Mastite', 'Mastitis', 'التهاب الثدي', 'Mastitis'),
          c('Mastose', 'Mastosis', 'التكيس الليفي الثديي', 'Mastosis'),
          c('Douleurs mammaires', 'Breast pain', 'آلام الثدي', 'Nyeri payudara'),
        ],
      },
      {
        id: 'uterus',
        name: t('Utérus', 'Uterus', 'الرحم', 'Rahim'),
        conditions: [
          c(
            'Cancer du col et du corps de l’utérus',
            'Cancer of the cervix and uterine body',
            'سرطان عنق الرحم وجسم الرحم',
            'Kanker serviks dan badan rahim'
          ),
          c('Fibromes utérins', 'Uterine fibroids', 'الأورام الليفية الرحمية', 'Fibroid rahim'),
          c('Myome utérin', 'Uterine myoma', 'الورم العضلي الرحمي', 'Mioma uteri'),
        ],
      },
      {
        id: 'ovaires',
        name: t('Ovaires', 'Ovaries', 'المبيضان', 'Ovarium'),
        conditions: [
          c('Troubles des ovaires', 'Ovarian disorders', 'اضطرابات المبيض', 'Gangguan ovarium'),
          c('Cancer des ovaires', 'Ovarian cancer', 'سرطان المبيض', 'Kanker ovarium'),
        ],
      },
      {
        id: 'vagin',
        name: t('Vagin', 'Vagina', 'المهبل', 'Vagina'),
        conditions: [
          c('Candidose', 'Candidiasis', 'داء المبيضات', 'Kandidiasis'),
          c('Vaginite', 'Vaginitis', 'التهاب المهبل', 'Vaginitis'),
          c('Sécheresse vaginale', 'Vaginal dryness', 'جفاف المهبل', 'Kekeringan vagina'),
          c('Pertes blanches', 'Vaginal discharge', 'إفرازات مهبلية', 'Keputihan'),
        ],
      },
      {
        id: 'vulve',
        name: t('Vulve et lèvres vaginales', 'Vulva and labia', 'الفرج والشفران', 'Vulva dan labia'),
        conditions: [
          c('Démangeaisons', 'Itching', 'الحكة', 'Gatal'),
          c('Gerçures', 'Chapping', 'تشقق', 'Luka lecet'),
        ],
      },
      {
        id: 'testicules',
        name: t('Testicules', 'Testicles', 'الخصيتان', 'Testis'),
        conditions: [
          c('Orchite', 'Orchitis', 'التهاب الخصية', 'Orkitis'),
          c('Cancer des testicules', 'Testicular cancer', 'سرطان الخصية', 'Kanker testis'),
        ],
      },
      {
        id: 'prostate',
        name: t('Prostate', 'Prostate', 'البروستاتا', 'Prostat'),
        conditions: [
          c('Troubles de la prostate', 'Prostate disorders', 'اضطرابات البروستاتا', 'Gangguan prostat'),
          c('Cancer de la prostate', 'Prostate cancer', 'سرطان البروستاتا', 'Kanker prostat'),
        ],
      },
      {
        id: 'organes-genitaux',
        name: t('Organes génitaux', 'Genital organs', 'الأعضاء التناسلية', 'Organ genital'),
        conditions: [
          c('Impuissance', 'Impotence', 'العجز الجنسي', 'Impotensi'),
          c('Frigidité', 'Frigidity', 'البرود الجنسي', 'Frigiditas'),
          c(
            'Maladies vénériennes',
            'Venereal diseases',
            'الأمراض المنقولة جنسياً',
            'Penyakit menular seksual'
          ),
        ],
      },
      {
        id: 'menstruation',
        name: t('Menstruation', 'Menstruation', 'الحيض', 'Menstruasi'),
        conditions: [
          c('Aménorrhée', 'Amenorrhea', 'انقطاع الطمث', 'Amenorea'),
          c('Ménorragies', 'Menorrhagia', 'غزارة الطمث', 'Menoragia'),
          c('Syndrome prémenstruel', 'Premenstrual syndrome', 'متلازمة ما قبل الحيض', 'Sindrom pramenstruasi'),
          c('Dysménorrhée', 'Dysmenorrhea', 'عسر الطمث', 'Dismenorea'),
        ],
      },
      {
        id: 'trompes-fallope',
        name: t('Trompes de Fallope', 'Fallopian tubes', 'قناتا فالوب', 'Tuba falopi'),
        conditions: [c('Salpingite', 'Salpingitis', 'التهاب قناتي فالوب', 'Salpingitis')],
      },
    ],
  },
  {
    id: 'endocrine',
    name: t(
      'Glandes et système endocrinien',
      'Glands and endocrine system',
      'الغدد والجهاز الصمّاوي',
      'Kelenjar dan sistem endokrin'
    ),
    categoryColor: '#B08040',
    organs: [
      {
        id: 'thyroide',
        name: t('Thyroïde', 'Thyroid', 'الغدة الدرقية', 'Tiroid'),
        conditions: [
          c('Maladie de Basedow', "Graves' disease", 'داء بازدوف', 'Penyakit Graves'),
          c('Goitre exophtalmique', 'Exophthalmic goiter', 'تضخم الغدة الدرقية الجحوضي', 'Gondok eksoftalmik'),
        ],
      },
      {
        id: 'glandes-surrenales',
        name: t('Glandes surrénales', 'Adrenal glands', 'الغدد الكظرية', 'Kelenjar adrenal'),
        conditions: [
          c('Maladie d’Addison', "Addison's disease", 'داء أديسون', 'Penyakit Addison'),
          c('Syndrome de Cushing', "Cushing's syndrome", 'متلازمة كوشينغ', 'Sindrom Cushing'),
        ],
      },
      {
        id: 'pancreas',
        name: t('Pancréas', 'Pancreas', 'البنكرياس', 'Pankreas'),
        conditions: [
          c('Pancréatite', 'Pancreatitis', 'التهاب البنكرياس', 'Pankreatitis'),
          c(
            'Troubles associés au diabète et à l’hypoglycémie',
            'Disorders associated with diabetes and hypoglycemia',
            'اضطرابات مرتبطة بالسكري ونقص سكر الدم',
            'Gangguan terkait diabetes dan hipoglikemia'
          ),
        ],
      },
      {
        id: 'hypophyse',
        name: t('Hypophyse', 'Pituitary gland', 'الغدة النخامية', 'Kelenjar hipofisis'),
        conditions: [
          c(
            'Rubrique spécifique de l’hypophyse',
            'Specific pituitary entry',
            'بند خاص بالغدة النخامية',
            'Entri khusus kelenjar hipofisis',
            t(
              'La source ne fournit qu’un intitulé de rubrique, pas de maladie ; conservé tel quel.',
              'The source only names a section entry, not a condition; retained verbatim.',
              'المصدر يذكر عنوان بند فقط وليس مرضاً؛ أُبقي كما هو.',
              'Sumber hanya menyebut judul entri, bukan penyakit; dipertahankan apa adanya.'
            )
          ),
        ],
      },
      {
        id: 'glande-pineale',
        name: t('Glande pinéale', 'Pineal gland', 'الغدة الصنوبرية', 'Kelenjar pineal'),
        conditions: [
          c(
            'Rubrique spécifique de la glande pinéale',
            'Specific pineal gland entry',
            'بند خاص بالغدة الصنوبرية',
            'Entri khusus kelenjar pineal',
            t(
              'La source ne fournit qu’un intitulé de rubrique, pas de maladie ; conservé tel quel.',
              'The source only names a section entry, not a condition; retained verbatim.',
              'المصدر يذكر عنوان بند فقط وليس مرضاً؛ أُبقي كما هو.',
              'Sumber hanya menyebut judul entri, bukan penyakit; dipertahankan apa adanya.'
            )
          ),
        ],
      },
      {
        id: 'thymus',
        name: t('Thymus', 'Thymus', 'الغدة الزعترية', 'Timus'),
        conditions: [
          c(
            'Troubles associés au système immunitaire',
            'Disorders associated with the immune system',
            'اضطرابات مرتبطة بالجهاز المناعي',
            'Gangguan terkait sistem kekebalan'
          ),
        ],
      },
      {
        id: 'glandes-salivaires',
        name: t('Glandes salivaires', 'Salivary glands', 'الغدد اللعابية', 'Kelenjar ludah'),
        conditions: [
          c('Oreillons', 'Mumps', 'النكاف', 'Gondongan'),
          c('Troubles de la salivation', 'Salivation disorders', 'اضطرابات إفراز اللعاب', 'Gangguan air liur'),
        ],
      },
      {
        id: 'ganglions-lymphatiques',
        name: t('Ganglions lymphatiques', 'Lymph nodes', 'العقد اللمفية', 'Kelenjar getah bening'),
        conditions: [
          c('Adénite', 'Adenitis', 'التهاب الغدد اللمفية', 'Adenitis'),
          c('Adénopathie', 'Adenopathy', 'اعتلال العقد اللمفية', 'Adenopati'),
          c('Lymphome', 'Lymphoma', 'اللمفوما', 'Limfoma'),
          c('Maladie de Hodgkin', "Hodgkin's disease", 'داء هودجكين', 'Penyakit Hodgkin'),
        ],
      },
    ],
  },
];

/** The seven organs that can be selected in the 3D body, mapped to their reference entry. */
export interface AnatomyConditionReference {
  anatomy: AnatomyReference;
  categoryId: string;
  organId: string;
  organ: ReferenceOrgan;
  category: ReferenceCategory;
}

export function anatomyConditionReferences(): AnatomyConditionReference[] {
  const out: AnatomyConditionReference[] = [];
  for (const category of CONDITION_CATEGORIES) {
    for (const organ of category.organs) {
      if (organ.anatomy) {
        out.push({ anatomy: organ.anatomy, categoryId: category.id, organId: organ.id, organ, category });
      }
    }
  }
  return out;
}

export function conditionReferenceForAnatomy(anatomy: string | null | undefined): AnatomyConditionReference | undefined {
  if (!anatomy) return undefined;
  return anatomyConditionReferences().find((ref) => ref.anatomy === anatomy);
}

export function textFor(text: LocalizedText, lang: string): string {
  const key = (['fr', 'en', 'ar', 'id'] as const).includes(lang as ConditionLang)
    ? (lang as ConditionLang)
    : 'en';
  return text[key] || text.en || text.fr;
}

/** Accent-insensitive, case-insensitive search normalisation. */
export function normalizeConditionSearch(value: string): string {
  return value
    .toString()
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .toLowerCase()
    .replace(/œ/g, 'oe')
    .replace(/æ/g, 'ae')
    .replace(/[’‘]/g, "'")
    .trim();
}

export function categoryMatchesQuery(category: ReferenceCategory, query: string): boolean {
  const q = normalizeConditionSearch(query);
  if (!q) return true;
  if (normalizeConditionSearch(category.name.fr + ' ' + category.name.en + ' ' + category.name.ar + ' ' + category.name.id).includes(q)) {
    return true;
  }
  return category.organs.some((organ) => organMatchesQuery(organ, query));
}

export function organMatchesQuery(organ: ReferenceOrgan, query: string): boolean {
  const q = normalizeConditionSearch(query);
  if (!q) return true;
  const names = normalizeConditionSearch(
    [organ.name.fr, organ.name.en, organ.name.ar, organ.name.id].join(' ')
  );
  if (names.includes(q)) return true;
  return organ.conditions.some((condition) => conditionMatchesQuery(condition, query));
}

export function conditionMatchesQuery(condition: ReferenceCondition, query: string): boolean {
  const q = normalizeConditionSearch(query);
  if (!q) return true;
  return normalizeConditionSearch(
    [condition.fr, condition.en, condition.ar, condition.id].join(' ')
  ).includes(q);
}

export function searchConditionCategories(query: string): ReferenceCategory[] {
  const q = normalizeConditionSearch(query);
  if (!q) return CONDITION_CATEGORIES;
  return CONDITION_CATEGORIES.map((category) => ({
    ...category,
    organs: category.organs
      .map((organ) => ({
        ...organ,
        conditions: organ.conditions.filter(
          (condition) =>
            conditionMatchesQuery(condition, q) ||
            normalizeConditionSearch(
              [organ.name.fr, organ.name.en, organ.name.ar, organ.name.id].join(' ')
            ).includes(q)
        ),
      }))
      .filter((organ) => organ.conditions.length > 0),
  })).filter((category) => category.organs.length > 0);
}

export function totalConditionCount(): number {
  return CONDITION_CATEGORIES.reduce(
    (sum, category) => sum + category.organs.reduce((n, organ) => n + organ.conditions.length, 0),
    0
  );
}
