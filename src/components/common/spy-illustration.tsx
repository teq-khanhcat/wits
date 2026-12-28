export function SpyIllustration({ size }: { size: number }) {
  return (
    <svg
      role="img"
      aria-label="Điệp viên bóng đen trong tâm ngắm"
      width={size}
      height={size}
      viewBox="0 0 200 200"
      style={{ flex: 'none', margin: '0 auto' }}
    >
      <g className="spin" fill="none" stroke="#b5484d">
        <circle
          cx="100"
          cy="100"
          r="95"
          strokeWidth="3"
          strokeDasharray="34 10 6 10"
        />
        <path d="M100 0v22M100 178v22M0 100h22M178 100h22" strokeWidth="5" />
      </g>
      <circle cx="100" cy="100" r="76" fill="#6e1d22" />
      <path
        d="M34 160Q48 122 82 118L100 148L118 118Q152 122 166 160Q140 178 100 178T34 160Z"
        fill="#0c0a0b"
      />
      <path
        d="M82 118L72 154L100 148L128 154L118 118"
        fill="none"
        stroke="#fff"
        strokeWidth="3"
      />
      <ellipse cx="100" cy="98" rx="30" ry="34" fill="#0c0a0b" />
      <path
        d="M66 76Q66 30 88 36L100 43L112 36Q134 30 134 76Z M38 80Q100 58 162 80Q100 98 38 80Z"
        fill="#0c0a0b"
      />
      <path
        d="M67 70Q100 62 133 70"
        stroke="#b5484d"
        strokeWidth="6"
        fill="none"
      />
      <path
        className="blink"
        d="M76 98L95 104L80 109ZM124 98L105 104L120 109Z"
        fill="#fff"
      />
      <path d="M100 150l-7 8l7 20l7-20Z" fill="#b5484d" />
    </svg>
  );
}
