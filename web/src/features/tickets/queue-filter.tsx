"use client";

import * as Dropdown from "@radix-ui/react-dropdown-menu";
import { Check, ChevronDown } from "lucide-react";
import { useState, type ComponentPropsWithoutRef } from "react";
import { ui } from "@/shared/ui";
import s from "./tickets.module.css";

type Props = Pick<ComponentPropsWithoutRef<"button">, "id" | "aria-describedby" | "aria-invalid"> & {
  name: string;
  defaultValue: string;
  allLabel: string;
  options: [value: string, label: string][];
};

export function QueueFilter({ name, defaultValue, allLabel, options, ...triggerProps }: Props) {
  const [value, setValue] = useState(defaultValue);
  const selected = options.find(([key]) => key === value);
  const currentValue = selected?.[0] ?? "";
  const valueId = `${triggerProps.id}-value`;
  const description = [triggerProps["aria-describedby"], valueId].filter(Boolean).join(" ");

  return (
    <Dropdown.Root modal={false}>
      <input type="hidden" name={name} value={currentValue} />
      <Dropdown.Trigger
        {...triggerProps}
        aria-describedby={description}
        className={`${ui.input} ${s.filterTrigger}`}
      >
        <span id={valueId}>{selected?.[1] ?? allLabel}</span>
        <ChevronDown className={s.filterChevron} size={16} aria-hidden />
      </Dropdown.Trigger>
      <Dropdown.Portal>
        <Dropdown.Content
          aria-labelledby={triggerProps.id}
          className={s.filterMenu}
          align="start"
          sideOffset={6}
          collisionPadding={12}
        >
          <Dropdown.RadioGroup value={currentValue} onValueChange={setValue}>
            {[["", allLabel], ...options].map(([key, label]) => (
              <Dropdown.RadioItem className={s.filterOption} key={key} value={key}>
                <span>{label}</span>
                <Dropdown.ItemIndicator className={s.filterCheck}>
                  <Check size={16} aria-hidden />
                </Dropdown.ItemIndicator>
              </Dropdown.RadioItem>
            ))}
          </Dropdown.RadioGroup>
        </Dropdown.Content>
      </Dropdown.Portal>
    </Dropdown.Root>
  );
}
