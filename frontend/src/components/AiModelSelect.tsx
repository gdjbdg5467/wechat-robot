import { ReloadOutlined } from '@ant-design/icons';
import { App, AutoComplete, Button, Space, Tooltip } from 'antd';
import React, { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { AiModels } from '@/constant/ai';

interface IRemoteModel {
	id: string;
	name?: string;
}

interface IProps {
	/** Form.Item 注入的值 */
	value?: string;
	/** Form.Item 注入的 onChange */
	onChange?: (value: string) => void;
	/** 当前表单中的 API 地址 */
	baseUrl?: string | null;
	/** 当前表单中的 API 密钥 */
	apiKey?: string | null;
	/** 单项设置留空时回退的全局 API 地址 */
	fallbackBaseUrl?: string | null;
	/** 单项设置留空时回退的全局 API 密钥 */
	fallbackApiKey?: string | null;
	placeholder?: string;
	style?: React.CSSProperties;
	allowClear?: boolean;
}

/**
 * AI 模型选择框：
 * 根据填写的 API 地址 + 密钥，自动向第三方 OpenAI 兼容接口获取模型列表；
 * 获取失败时仍可手动输入，并保留内置模型作为兜底。
 */
const AiModelSelect = (props: IProps) => {
	const { message } = App.useApp();
	const { value, onChange, baseUrl, apiKey, fallbackBaseUrl, fallbackApiKey, placeholder, style, allowClear } = props;

	const effectiveBaseUrl = (baseUrl || fallbackBaseUrl || '').trim();
	const effectiveApiKey = (apiKey || fallbackApiKey || '').trim();

	const [remoteModels, setRemoteModels] = useState<IRemoteModel[]>([]);
	const [loading, setLoading] = useState(false);
	const lastFetchedRef = useRef('');

	const fetchModels = useCallback(
		async (showError: boolean) => {
			if (!effectiveBaseUrl) {
				setRemoteModels([]);
				return;
			}
			const key = `${effectiveBaseUrl}|${effectiveApiKey}`;
			setLoading(true);
			try {
				const query = new URLSearchParams({ base_url: effectiveBaseUrl });
				if (effectiveApiKey) {
					query.set('api_key', effectiveApiKey);
				}
				const resp = await fetch(`/api/v1/ai/models?${query.toString()}`, {
					credentials: 'include',
					headers: { Accept: 'application/json' },
				});
				const json = (await resp.json()) as {
					code?: number;
					message?: string;
					data?: IRemoteModel[];
				};
				if (json?.code !== 200) {
					throw new Error(json?.message || '获取模型列表失败');
				}
				setRemoteModels(Array.isArray(json.data) ? json.data : []);
				lastFetchedRef.current = key;
			} catch (error) {
				setRemoteModels([]);
				if (showError) {
					message.error((error as Error).message || '获取模型列表失败');
				}
			} finally {
				setLoading(false);
			}
		},
		[effectiveBaseUrl, effectiveApiKey, message],
	);

	// API 地址或密钥变化后自动重新获取
	useEffect(() => {
		const key = `${effectiveBaseUrl}|${effectiveApiKey}`;
		if (!effectiveBaseUrl || key === lastFetchedRef.current) {
			return;
		}
		const timer = window.setTimeout(() => {
			fetchModels(false);
		}, 600);
		return () => window.clearTimeout(timer);
	}, [effectiveBaseUrl, effectiveApiKey, fetchModels]);

	const options = useMemo(() => {
		const map = new Map<string, { label: React.ReactNode; value: string }>();
		remoteModels.forEach(item => {
			if (!item?.id) {
				return;
			}
			map.set(item.id, {
				label: item.name && item.name !== item.id ? `${item.id}（${item.name}）` : item.id,
				value: item.id,
			});
		});
		AiModels.forEach(item => {
			if (!map.has(item.value)) {
				map.set(item.value, item);
			}
		});
		return Array.from(map.values());
	}, [remoteModels]);

	return (
		<Space.Compact style={{ width: '100%' }}>
			<AutoComplete
				value={value}
				onChange={onChange}
				placeholder={placeholder}
				style={{ flex: 1, ...style }}
				options={options}
				allowClear={allowClear}
			/>
			<Tooltip title="从填写的 API 地址自动获取模型列表">
				<Button
					icon={<ReloadOutlined />}
					loading={loading}
					onClick={() => fetchModels(true)}
				/>
			</Tooltip>
		</Space.Compact>
	);
};

export default AiModelSelect;
