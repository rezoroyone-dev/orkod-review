/**
 * Integrity guard for the organ / condition reference.
 *
 * The supplied French source list is the editorial source of truth. This test
 * does not "fix" it: it fails if a system, organ, condition or translation is
 * lost, if a 3D organ mapping disappears, or if search stops handling accents,
 * case and the four site languages.
 */
import { describe, it, expect } from 'vitest';
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import {
  CONDITION_CATEGORIES,
  anatomyConditionReferences,
  conditionReferenceForAnatomy,
  normalizeConditionSearch,
  searchConditionCategories,
  textFor,
  totalConditionCount,
} from '@/data/conditions';

const EXPECTED_CATEGORY_IDS = [
  'digestive',
  'respiratory',
  'circulation',
  'nervous',
  'urinary',
  'skin',
  'eyes',
  'musculoskeletal',
  'reproductive',
  'endocrine',
];

const EXPECTED_ANATOMY = [
  'brain',
  'lungs',
  'heart',
  'liver',
  'stomach',
  'intestines',
  'kidneys',
];

const LOCALES = ['en', 'fr', 'ar', 'id'] as const;

function hasCondition(fr: string): boolean {
  return CONDITION_CATEGORIES.some((category) =>
    category.organs.some((organ) => organ.conditions.some((condition) => condition.fr === fr))
  );
}

function organNamed(fr: string) {
  return CONDITION_CATEGORIES.flatMap((category) =>
    category.organs.filter((organ) => organ.name.fr === fr).map((organ) => ({ category, organ }))
  );
}

const locales = Object.fromEntries(
  LOCALES.map((locale) => [
    locale,
    JSON.parse(readFileSync(resolve(process.cwd(), 'src/locales', `${locale}.json`), 'utf8')),
  ])
) as Record<(typeof LOCALES)[number], Record<string, string>>;

describe('organ / condition reference data', () => {
  it('contains the ten supplied body systems in order', () => {
    expect(CONDITION_CATEGORIES.map((category) => category.id)).toEqual(EXPECTED_CATEGORY_IDS);
  });

  it('keeps every organ and condition fully translated and non-blank', () => {
    expect(CONDITION_CATEGORIES.length).toBeGreaterThan(0);
    for (const category of CONDITION_CATEGORIES) {
      for (const locale of LOCALES) {
        expect(textFor(category.name, locale).trim(), `${category.id}.${locale}`).not.toBe('');
      }
      for (const organ of category.organs) {
        expect(organ.conditions.length, `${category.id}/${organ.id} has no conditions`).toBeGreaterThan(0);
        for (const locale of LOCALES) {
          expect(textFor(organ.name, locale).trim(), `${category.id}/${organ.id}.${locale}`).not.toBe('');
        }
        for (const condition of organ.conditions) {
          for (const locale of LOCALES) {
            expect(
              textFor(condition, locale).trim(),
              `${category.id}/${organ.id}/${condition.fr}.${locale}`
            ).not.toBe('');
            if (condition.reviewNote) {
              expect(
                textFor(condition.reviewNote, locale).trim(),
                `${condition.fr}.reviewNote.${locale}`
              ).not.toBe('');
            }
          }
        }
      }
    }
  });

  it('has unique category ids and unique organ ids inside each category', () => {
    expect(new Set(CONDITION_CATEGORIES.map((category) => category.id)).size).toBe(
      CONDITION_CATEGORIES.length
    );
    for (const category of CONDITION_CATEGORIES) {
      const ids = category.organs.map((organ) => organ.id);
      expect(new Set(ids).size, `${category.id} has duplicate organ ids`).toBe(ids.length);
    }
  });

  it('preserves distinctive entries from every supplied system', () => {
    const anchors = [
      'Aphtes',
      'Brûlures d’estomac',
      'Cirrhose',
      'Asthme',
      'Bronchite',
      'Infarctus du myocarde',
      'Anémie',
      'AVC',
      'Maladie de Parkinson',
      'Néphrite',
      'Cystite',
      'Acné',
      'Eczéma',
      'Myopie',
      'Cataracte',
      'Arthrose',
      'Ostéoporose',
      'Fibromes utérins',
      'Diabète',
      'Maladie de Basedow',
    ];
    for (const entry of anchors) {
      expect(hasCondition(entry), `missing source entry: ${entry}`).toBe(true);
    }
  });

  it('maps only the seven real 3D organs, one reference each', () => {
    const refs = anatomyConditionReferences();
    expect(refs.map((ref) => ref.anatomy).sort()).toEqual([...EXPECTED_ANATOMY].sort());
    expect(new Set(refs.map((ref) => ref.anatomy)).size).toBe(refs.length);
    for (const anatomy of EXPECTED_ANATOMY) {
      expect(conditionReferenceForAnatomy(anatomy), `no reference for ${anatomy}`).toBeDefined();
    }
    expect(conditionReferenceForAnatomy('spleen')).toBeUndefined();
  });

  it('points organ and body pages at real organs with real conditions', () => {
    expect(organNamed('Cœur').length).toBeGreaterThan(0);
    expect(organNamed('Cerveau').length).toBeGreaterThan(0);
    expect(conditionReferenceForAnatomy('brain')?.categoryId).toBe('nervous');
    expect(conditionReferenceForAnatomy('lungs')?.categoryId).toBe('respiratory');
    expect(conditionReferenceForAnatomy('heart')?.categoryId).toBe('circulation');
    expect(conditionReferenceForAnatomy('liver')?.categoryId).toBe('digestive');
    expect(conditionReferenceForAnatomy('stomach')?.categoryId).toBe('digestive');
    expect(conditionReferenceForAnatomy('intestines')?.categoryId).toBe('digestive');
    expect(conditionReferenceForAnatomy('kidneys')?.categoryId).toBe('urinary');
  });

  it('counts every condition exactly once', () => {
    const counted = CONDITION_CATEGORIES.reduce(
      (sum, category) => sum + category.organs.reduce((n, organ) => n + organ.conditions.length, 0),
      0
    );
    expect(totalConditionCount()).toBe(counted);
    expect(totalConditionCount()).toBeGreaterThan(200);
  });
});

describe('reference search', () => {
  it('normalises case, accents and whitespace', () => {
    expect(normalizeConditionSearch('  ÉPILEPSIE  ')).toBe('epilepsie');
    expect(normalizeConditionSearch('Cœur')).toBe('coeur');
  });

  it('finds a French term written without accents', () => {
    const results = searchConditionCategories('epilepsie');
    expect(results.some((category) => category.organs.some((organ) =>
      organ.conditions.some((condition) => condition.fr === 'Épilepsie')
    ))).toBe(true);
  });

  it('finds the same condition through its English, Arabic and Indonesian names', () => {
    for (const query of ['asthma', 'الربو', 'asma']) {
      const results = searchConditionCategories(query);
      expect(results.length, `no result for ${query}`).toBeGreaterThan(0);
      expect(results.some((category) => category.id === 'respiratory')).toBe(true);
    }
  });

  it('finds organs as well as conditions', () => {
    for (const query of ['foie', 'liver', 'الكبد', 'hati']) {
      expect(searchConditionCategories(query).some((category) => category.id === 'digestive')).toBe(
        true
      );
    }
  });

  it('returns an empty list for a term that does not exist', () => {
    expect(searchConditionCategories('zzzz-not-a-condition')).toEqual([]);
  });
});

describe('reference page translations', () => {
  const keys = [
    'Nav_Conditions',
    'Conditions_Title',
    'Conditions_Subtitle',
    'Conditions_Search_Placeholder',
    'Conditions_All_Systems',
    'Conditions_Disclaimer_Title',
    'Conditions_Disclaimer',
    'Conditions_About_Title',
    'Conditions_Source',
    'Conditions_Reference_Title',
    'Conditions_Reference_Intro',
    'Conditions_Symptoms_CTA_Title',
  ];

  it('has every page string in all four locales', () => {
    for (const key of keys) {
      for (const locale of LOCALES) {
        expect(locales[locale][key], `${locale}.${key}`).toBeTruthy();
      }
    }
  });

  it('keeps the {organ} placeholder in every reference intro', () => {
    for (const locale of LOCALES) {
      expect(locales[locale].Conditions_Reference_Intro).toContain('{organ}');
    }
  });

  it('states clearly that the reference is not a diagnosis', () => {
    for (const locale of LOCALES) {
      const disclaimer = locales[locale].Conditions_Disclaimer.toLowerCase();
      expect(disclaimer).toContain(
        { en: 'not a diagnosis', fr: 'pas un diagnostic', ar: 'ليس تشخيص', id: 'bukan diagnosis' }[
          locale
        ]
      );
      expect(disclaimer).toContain(
        {
          en: 'consult a qualified health professional',
          fr: 'consultez toujours un professionnel de santé qualifié',
          ar: 'استشر دائماً مختصاً صحياً مؤهلاً',
          id: 'konsultasikan dengan tenaga kesehatan profesional',
        }[locale]
      );
    }
  });
});
